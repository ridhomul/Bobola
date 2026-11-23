# ADR-0017: Falco runtime security with modern eBPF driver

- **Status:** Accepted
- **Date:** 2026-11-23
- **Supersedes:** none
- **Extends:** [0016](0016-m5-production-isolation.md)

## Context

PRD §7.2 and `AGENTS.md` §12 specify Falco for host and container runtime
security threat detection. Milestone 6 (M6-6) requires deploying Falco on the
host with detection rules covering interactive shell execution in containers,
privilege escalation, unauthorized sensitive file access, and abnormal binary
modifications, while maintaining least-privilege containerization and avoiding
false positives from normal application routines.

The Bobola deployment host (`70.153.141.126`) runs Ubuntu 24.04.5 LTS on Azure
with Linux kernel `7.0.0-1017-azure`.

Two driver options exist for Falco:
1. **Traditional kernel module (`kmod`) or older eBPF probe:** Requires compiling
   against host kernel headers (`/usr/src/linux-headers-...`) or pulling
   precompiled driver objects. This requires build tooling on the host, introduces
   maintenance friction across kernel updates, and risks kernel panics.
2. **Modern eBPF driver with CO-RE (Compile Once – Run Everywhere):** Uses
   kernel BTF (BPF Type Format) available at `/sys/kernel/btf/vmlinux` and the
   built-in eBPF skeleton shipped inside the Falco binary. No external kernel
   module loading or runtime compilation is required.

Initial testing with older Falco releases (v0.39.1) showed libbpf CO-RE
relocation failures against the newer Linux 7.0 Azure kernel due to internal
`struct mm_struct.rss_stat` layout discrepancies. Falco v0.45.2 incorporates
updated libbpf definitions with native support for modern 6.x and 7.0 kernels.

## Decision

1. **Deploy Falco container via Docker Compose:**
   Falco is deployed as service `falco` in Compose project `fcos-falco` located at
   `/opt/fcos/falco/compose.yaml`, using official image `falcosecurity/falco:0.45.2`.

2. **Driver Selection:**
   Use the `modern_ebpf` engine. It reads `/sys/kernel/btf/vmlinux` and attaches
   to host tracepoints directly without compiling or inserting out-of-tree kernel
   modules.

3. **Container Least Privilege Model:**
   - `read_only: true`: Container root filesystem is mounted read-only, using
     in-memory `tmpfs` mounts for `/tmp` and `/run`.
   - `network_mode: none`: Falco has no network interfaces and opens no external
     listening ports. The internal health webserver is explicitly disabled
     (`webserver.enabled: false`).
   - `pid: host`: Necessary for Falco to track processes accurately across container
     PID namespaces and map process hierarchies.
   - `cap_drop: [ALL]`: All capabilities are dropped by default.
   - `cap_add: [SYS_ADMIN, SYS_RESOURCE, SYS_PTRACE]`: Added capabilities are
     strictly limited to what eBPF tracing and container process inspection require.
   - `security_opt: [apparmor:unconfined]`: Required because standard Docker
     AppArmor profile denies `ptrace` tracing calls needed by libbpf/scap.
   - Minimal read-only host mounts:
     - `/var/run/docker.sock:/host/var/run/docker.sock:ro` (container metadata)
     - `/proc:/host/proc:ro` (process inspection)
     - `/etc:/host/etc:ro` (user/group resolution)
     - `/sys/kernel/tracing:/sys/kernel/tracing:ro` (tracefs tracepoints)
     - `/sys/kernel/btf:/sys/kernel/btf:ro` (CO-RE type definitions)
   - Writable event destination: `/var/log/falco:/var/log/falco:rw`.

4. **Configuration and Rules Structure:**
   - Overrides are provided via drop-in configuration file
     `/etc/falco/config.d/falco.local.yaml`, leaving the default `/etc/falco/falco.yaml`
     intact and preserving plugin discovery (`libcontainer.so`).
   - Output is structured JSON (`json_output: true`) written to
     `/var/log/falco/events.json` and container stdout.
   - Detection rules in `/etc/falco/falco_rules.local.yaml` target:
     - `Terminal Shell in Container` (Warning)
     - `Privilege Escalation via Sudo or Su in Container` (Critical)
     - `Read Sensitive Shadow File in Container` (Critical)
     - `Write Below System Binary Dir in Container` (Error)
     - `Private Key File Access in Container` (Warning)
   - Macro overrides (`user_known_read_sensitive_files_activities` and
     `user_shell_container_exclusions`) tune out periodic container healthchecks
     (`pg_isready` in PostgreSQL, `resty` and nginx process checks in Kong) without
     disabling general detection rules.

## Consequences

- Zero network exposure: Falco cannot be probed or attacked over TCP/IP.
- Low resource footprint: Measured at ~52 MiB RAM (0.66% host memory) and <1% CPU
  at idle.
- Safe kernel interaction: Modern eBPF runs through the kernel BPF verifier,
  avoiding out-of-tree kernel modules.
- Controlled test execution verified detection of interactive shell execution, `su`
  privilege escalation, sensitive shadow file reading, system binary writes, and
  private key access inside application containers.
