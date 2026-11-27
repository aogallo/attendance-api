# Embedded Swagger UI

The Go API serves read-only documentation at `/docs/` without a separate process, CDN or runtime asset download. The sole `api/openapi.yaml` is embedded by package `api`; update it and rebuild the binary rather than maintaining a second specification.

## Provenance

Vendored upstream distribution assets are Swagger UI **5.35.0**, copied unchanged from `swaggerapi/swagger-ui:v5.35.0`, image digest:

```text
sha256:3e7305b17cb806a2925ed16145eae469a6084ab50d82fcec7ede600bba91650b
```

Upstream: https://github.com/swagger-api/swagger-ui/tree/v5.35.0

| File in static/ | SHA-256 |
| --- | --- |
| swagger-ui-bundle.js | 5b276512b7d62ea9fbc5f464fe3349971ea3962c8c60bfdb692993e243095d0b |
| swagger-ui.css | 5ed08757e53da3e026d6cbecc61fe5d43585c9560b302d534ad56692519a273d |
| swagger-ui-bundle.js.LICENSE.txt | 37eb6e7e59aed57b2c1acf076574b818ea07b74265717e0bd67b59e0baf9abbb |
| LICENSE | cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30 |

`LICENSE` is the upstream Apache-2.0 license from the same release; the bundle's third-party notices are retained. `index.html` and `swagger-initializer.js` are application-owned configuration, not upstream assets.

## Deliberate updates

1. Select a fixed upstream release, inspect its changes and obtain the distribution JS/CSS plus license/notices.
2. Replace only the vendored distribution files, preserve legal notices, and update version, provenance and checksums here.
3. Run `make check` and the documentation/guard tests. Open `/docs/` in a browser; verify the contract loads with no external requests and no Try it out controls.

Only explicitly registered asset paths are served: no filesystem or directory listing is exposed. Scripts and contract are same-origin, URL query overrides and the online validator are disabled, and interactive submission is disabled. Documentation does not grant a role or bypass organization guards. Local loopback exposure remains the approved policy; a public deployment is not authorized by this implementation.
