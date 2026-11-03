> **Project rule.** APIs are Go services behind Kong; identity is Clerk/OIDC and
> authorization is enforced server-side (`AGENTS.md` §7–§8). The PRD does not
> define an API versioning convention or a canonical error schema (§16): propose
> and document a convention, do not assume one is approved. Contract-first design
> must respect service boundaries and the deny-by-default permission matrix;
> asterisked permissions stay disabled until the club decides. Do not let one
> service read or modify another service's database tables.
