# API contracts

The service contracts are OpenAPI 3.0.3 files under each service directory.
They follow [API conventions](../api-conventions.md) and the
[error schema](../adr/0009-error-schema.md).

| Service | Contract | Status |
| --- | --- | --- |
| Player | [services/player/api/openapi.yaml](../../services/player/api/openapi.yaml) | Public CRUD, profile photo, and internal reference documented |
| Match | [services/match/api/openapi.yaml](../../services/match/api/openapi.yaml) | Public CRUD and internal reference documented |
| Performance | [services/performance/api/openapi.yaml](../../services/performance/api/openapi.yaml) | Health/readiness skeleton; domain paths pending B |
| Medical | [services/medical/api/openapi.yaml](../../services/medical/api/openapi.yaml) | Health/readiness skeleton; domain paths pending B |
| Contract | [services/contract/api/openapi.yaml](../../services/contract/api/openapi.yaml) | Health/readiness skeleton; domain paths pending B |

Internal operations are marked `x-internal: true` and are not routed through
Kong. Each service keeps its own `components.schemas.Error` copy aligned with
ADR-0009.

## Validation

Parse the YAML and check that every internal `$ref` resolves. An OpenAPI linter
is not selected yet; the tool and rules are `[VERIFY]`.

```bash
python3 - <<'PY'
import yaml
from pathlib import Path

def resolve(doc, ref):
    node = doc
    for part in ref[2:].split('/'):
        node = node[part]
    return node

def refs(node):
    if isinstance(node, dict):
        for key, value in node.items():
            if key == '$ref':
                yield value
            else:
                yield from refs(value)
    elif isinstance(node, list):
        for item in node:
            yield from refs(item)

for path in sorted(Path('services').glob('*/api/openapi.yaml')):
    doc = yaml.safe_load(path.read_text())
    for ref in refs(doc):
        resolve(doc, ref)
    print(f'{path}: ok')
PY
```
