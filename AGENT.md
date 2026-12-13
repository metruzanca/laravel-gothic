# laravel-gothic

The adapter that runs a [gothic](https://github.com/metruzanca/gothic) app
inside a [Laravel Go](https://laravel.com/go) application.

## Conventions

- The adapter package is named `gothic`. It re-exports the core surface app
  code needs, and adds `Page`, `Markup`, `NewRegistrar`, `Fail`, `Session`, and
  `User`.
- `.gth` preludes and generated files import core gothic. Route and handler
  files import this package. Both are named `gothic` and live in different
  files. They never need to be imported together.
- `gothic.Page` renders the app into the packaged `gothic::app` view, which
  calls `{{head}}`. Apps override it at
  `resources/views/vendor/gothic/app.html`.
- Procedures are generated Go. `RegisterProcedures` takes a
  `gothic.ProcedureRegistrar`; `gothic.NewRegistrar(route)` mounts one
  `POST /_gothic/rpc/<name>` route per procedure in the web group.
- A procedure takes one typed argument or none. The registrar binds the argument
  and, when it defines a Laravel `Rules` method, validates it before `Run`.
- Assets are served from `/_gothic/` in the bare group by the package's
  `Register` method. Module URLs are content-hashed.
- `PageWithProps` names a page and carries typed props. `RouteURL` builds a
  URL from a named Laravel route.
- Procedures accept JSON and url-encoded forms. Form validation returns
  `web.InputError` so Laravel flashes errors and redirects.
- gothic no longer ships a server. Laravel owns routing, sessions, CSRF,
  models, validation, and metadata. Cathedral is the standalone host.

## Versions

`go.mod` pins a gothic pseudo-version and `go.laravel.com@v0.3.0`. Bump both
deliberately and test. The canary workflow runs against gothic `main` and the
latest Laravel Go every night, so upstream breakage shows up there first.

The example in `example/todomvc` is its own module with a `replace` back to this
checkout. It pins gothic separately.

## Verification

```sh
mise run check
```

The task formats with goimports, lints, builds, vets, and tests the adapter and
the example. CI runs the same checks without rewriting files. The canary
workflow tests the latest upstream versions.

## Repositories

- [gothic](https://github.com/metruzanca/gothic): the UI layer.
- [cathedral](https://github.com/metruzanca/cathedral): the standalone host.
- [gothic.run](https://github.com/metruzanca/gothic.run): the docs site, with
  the Laravel guide at `/guides/laravel`.
