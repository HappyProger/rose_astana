# Generated API documentation

`swagger.json` in this directory is generated from the `@Summary` / `@Router`
annotations on the handlers. It is not committed, because a generated file in
version control drifts from the code it describes and produces noisy diffs.

Generate it with:

```sh
make docs
```

The API serves it at `/swagger/` when `SWAGGER_ENABLED` is true, which is the
default outside production. If the file is absent, that endpoint returns a 404
explaining how to generate it — the API itself works either way, so a fresh
checkout never needs a code generator just to build.
