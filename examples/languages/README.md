# Lightweight language validation

The repository's primary example remains Rust. These small supplementary fixtures
are built only by `.github/workflows/language-validation.yml` using manual dispatch.
Choose exactly one of `java`, `go`, or `typescript`; `marker` must not contain secrets.

- Java: Temurin 21, no third-party dependencies. Run from `java/`:
  ```sh
  mkdir -p build/classes
  javac --release 21 -d build/classes src/example/Main.java
  jar --create --file build/app.jar --main-class example.Main -C build/classes .
  java -jar build/app.jar
  ```
  The workflow caches compiled classes, not Maven/Gradle dependencies, and always
  rebuilds the JAR.
- Go: toolchain 1.27.3; `go.mod`/`go.sum` lock the `github.com/google/uuid` sample
  dependency. Run from `go/`:
  ```sh
  go mod download
  go mod verify
  mkdir -p build
  CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o build/app .
  ./build/app
  ```
  The workflow checks `file` and absence of ELF `INTERP` before uploading.
- TypeScript: Node 24.22.2; TypeScript 5.9.3 and integrity hash are committed in
  `package-lock.json`. Run from `typescript/`:
  ```sh
  npm ci --include=dev --ignore-scripts --no-audit --no-fund --registry=https://registry.npmjs.org
  npx --no-install tsc --version
  npm run build
  node dist/main.js
  ```
  Explicit `--include=dev` prevents a production environment from silently omitting
  the locked local compiler. `node_modules` is not part of the delivered artifact;
  the emitted JavaScript has no runtime dependencies.

The single matrix job runs on Ubuntu 24.04 with a 10-minute timeout. Each artifact
is named `language-<language>-<run_attempt>` and retained for 3 days. It contains a
tarball, its SHA-256 checksum, and a marker. The tarball contains runtime output,
tool versions, metadata, and per-file `SHA256SUMS`. Compare the tarball hash with
the job log; GitHub's outer ZIP digest is a different hash and object.

This is a repeatable build recipe, not a claim that tar/JAR bytes are bit-for-bit
identical across runs: metadata and archive timestamps intentionally vary.
