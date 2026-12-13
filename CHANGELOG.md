## [2.1.1](https://github.com/majklovec/ctrlirl-coder/compare/v2.1.0...v2.1.1) (2026-12-13)


### Bug Fixes

* **srtla:** skip dead uplinks instead of killing the data path ([e6abf90](https://github.com/majklovec/ctrlirl-coder/commit/e6abf90d5c39d31f10c49f1d53849341433f3ea5))

# [2.1.0](https://github.com/majklovec/ctrlirl-coder/compare/v2.0.0...v2.1.0) (2026-12-09)


### Features

* **compositor:** gate alsasrc recovery on audio present ([ce0b5bc](https://github.com/majklovec/ctrlirl-coder/commit/ce0b5bc23f4dc158a8570913e5cd37eca9c139b9))

# [2.0.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.6...v2.0.0) (2026-12-01)


### Bug Fixes

* **compositor:** remove dmabuf bridge ([20766a2](https://github.com/majklovec/ctrlirl-coder/commit/20766a2be044f4f479ed409fff2126f90357f4a1))
* **compositor:** target CERALIVE MPP fork ([d4494f7](https://github.com/majklovec/ctrlirl-coder/commit/d4494f77f23e5d4a9de1d034d642d0d60267c706))


### BREAKING CHANGES

* **compositor:** the coder now requires the CERALIVE/gstreamer-rockchip fork; JeffyCN MPP plugins, the DMABuf bridge env var, and bps encoder properties are no longer supported.

## [1.8.6](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.5...v1.8.6) (2026-12-01)


### Bug Fixes

* **compositor:** repair backoff and DMABuf ([c2fd701](https://github.com/majklovec/ctrlirl-coder/commit/c2fd7017edec241c312a85b9f109ed38329105d9))

## [1.8.5](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.4...v1.8.5) (2026-12-01)


### Bug Fixes

* keep source-recovery backoff alive under the Go 1.26.8 DCE bug ([4f90356](https://github.com/majklovec/ctrlirl-coder/commit/4f903560edb6d4c60179d4684a0d6d7cd57133d2))

## [1.8.5](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.4...v1.8.5) (2026-12-01)


### Bug Fixes

* keep source-recovery backoff alive under the Go 1.26.8 DCE bug ([4f90356](https://github.com/majklovec/ctrlirl-coder/commit/4f903560edb6d4c60179d4684a0d6d7cd57133d2))

## [1.8.4](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.3...v1.8.4) (2026-12-01)


### Bug Fixes

* exponential backoff for source recovery ([9eecc7e](https://github.com/majklovec/ctrlirl-coder/commit/9eecc7e41ddacc55cbd4ea90b6e6d61c1dfa3e0d))

## [1.8.3](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.2...v1.8.3) (2026-12-01)


### Bug Fixes

* **ci:** index.html deb links point at real apt paths ([f973727](https://github.com/majklovec/ctrlirl-coder/commit/f973727805f36dc7e94823f6549487deef25c238))

## [1.8.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.1...v1.8.2) (2026-12-01)


### Bug Fixes

* **ci:** drop self-listening workflow_run, fix overlay needs ([ceb4f0c](https://github.com/majklovec/ctrlirl-coder/commit/ceb4f0c91d98421ad96a8a6bee40ac15fc858a68))
* **ci:** ship fresh release to Pages on tag-cutting runs ([35d0e44](https://github.com/majklovec/ctrlirl-coder/commit/35d0e44ea33332e781b394300678917a79674519))

## [1.8.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.8.0...v1.8.1) (2026-12-01)


### Bug Fixes

* **ci:** keep arm64 cgo env one unbroken continuation ([c08f1b9](https://github.com/majklovec/ctrlirl-coder/commit/c08f1b9164a95cb9faf35495516e6d1cc11476aa))

# [1.8.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.7.1...v1.8.0) (2026-12-01)


### Features

* **version:** expose stamped release version ([6b98695](https://github.com/majklovec/ctrlirl-coder/commit/6b9869563136f5b37fc29a679e29c88797254006))

## [1.7.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.7.0...v1.7.1) (2026-12-01)


### Bug Fixes

* **compositor:** restart pipeline on device loss ([2a97990](https://github.com/majklovec/ctrlirl-coder/commit/2a979904b31e386e1a4bd331e2e66c1bdf33b54f))

# [1.7.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.6.2...v1.7.0) (2026-12-01)


### Features

* **compositor:** rebuild lost device sources ([84070ff](https://github.com/majklovec/ctrlirl-coder/commit/84070fff1875f71d3983d37fb6858d8bce48665c))

## [1.6.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.6.1...v1.6.2) (2026-11-30)


### Bug Fixes

* **srtla:** skip reload when config unchanged ([7529ed2](https://github.com/majklovec/ctrlirl-coder/commit/7529ed2acbaae28c3c3029688500d0a35b7aa6b4))

## [1.6.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.6.0...v1.6.1) (2026-11-30)


### Bug Fixes

* **adaptive:** prevent stale loss collapse ([7e128c5](https://github.com/majklovec/ctrlirl-coder/commit/7e128c575cae20b081ef3bd42db10aedc9a95219))

# [1.6.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.5.0...v1.6.0) (2026-11-30)


### Bug Fixes

* **pipeline:** sync appsink to clock ([789c0cc](https://github.com/majklovec/ctrlirl-coder/commit/789c0cc0521eea0c3aff3176eca3bfb14f2f0862))
* **srtla:** accept receiver feedback from any local IP (port match) ([b233bc1](https://github.com/majklovec/ctrlirl-coder/commit/b233bc103b38ba3ddb57374ea6b828f06ba10577))


### Features

* **api:** add config get/set RPC ([c7f5fc5](https://github.com/majklovec/ctrlirl-coder/commit/c7f5fc559d337aac41a3a62056c73dfbd1cb6636))

# [1.5.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.4.0...v1.5.0) (2026-11-29)


### Features

* **api:** add /srtla JSON snapshot ([224a796](https://github.com/majklovec/ctrlirl-coder/commit/224a79611ebbdfda3fc569e79db68ed0d464aa29))

# [1.4.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.9...v1.4.0) (2026-11-29)


### Features

* add A/V delay and unmanaged bitrate ([7b8ae95](https://github.com/majklovec/ctrlirl-coder/commit/7b8ae9597267a7636cf84a4e312bd07e3f34a0af))

## [1.3.9](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.8...v1.3.9) (2026-11-28)


### Bug Fixes

* **browser:** kill Chrome's whole process group; stop leaking its home dir ([9abfddd](https://github.com/majklovec/ctrlirl-coder/commit/9abfddd02c768838262fcda26d4ce8ceb2e1a468))
* **rpc:** scene.names of an empty registry is [] again, not null ([97e74f1](https://github.com/majklovec/ctrlirl-coder/commit/97e74f199b25645e0879a5c5baa59ea7fa3d8192))
* **scene:** apply pad and filter changes of one edit; report param type errors ([5da6ac7](https://github.com/majklovec/ctrlirl-coder/commit/5da6ac7e873f98d11c75940b488a90e144379187))
* **srt:** convert max_bandwidth_kbps to the bytes/s SRTO_MAXBW takes ([84e30da](https://github.com/majklovec/ctrlirl-coder/commit/84e30da4f02b98910a5134cf3a5218574e747300))
* **srtla:** NAK burst window re-read stale counts and panicked on a clock step ([41322e0](https://github.com/majklovec/ctrlirl-coder/commit/41322e075507a8f60fb59a88f2a72e8d3065d411))


### Performance Improvements

* **browser:** decode CDP frames in one pass; shortcut around JSON for screencast ([2de48cc](https://github.com/majklovec/ctrlirl-coder/commit/2de48ccbe47b6d8d4d55dc6cf80f9e802d992346))
* **gstpull:** drain the appsink in one cgo call per batch; flush when idle ([6a939cd](https://github.com/majklovec/ctrlirl-coder/commit/6a939cd8c4df277ec93963b600713c9cafed38ba))
* **srtla:** one lock per uplink per packet; scheduler state on the uplink ([766df12](https://github.com/majklovec/ctrlirl-coder/commit/766df12c150943c03f470a7b4ca3c57c61cf919e))
* **testcode:** reuse the frame buffer; fill rectangles by row ([f14ed45](https://github.com/majklovec/ctrlirl-coder/commit/f14ed4590122c1f20f4d40bbadd79a2ac49a7d89))

## [1.3.8](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.7...v1.3.8) (2026-11-28)


### Bug Fixes

* **apt:** key ([84baf03](https://github.com/majklovec/ctrlirl-coder/commit/84baf0329648fb00547b00f7226da8e8e0d627be))

## [1.3.7](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.6...v1.3.7) (2026-11-27)


### Bug Fixes

* **ci:** hand-roll apt Release; ship uncompressed Packages ([8add17c](https://github.com/majklovec/ctrlirl-coder/commit/8add17c1a967da4ff4c7ba024702eb43bfc19b67))

## [1.3.6](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.5...v1.3.6) (2026-11-27)


### Bug Fixes

* **ci:** correct Pages index asset links ([227d703](https://github.com/majklovec/ctrlirl-coder/commit/227d703abf269bbb705f3fa46804eccf3b5faf5d))

## [1.3.5](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.4...v1.3.5) (2026-11-27)


### Bug Fixes

* **ci:** retry Pages deploy on transient artifact fetch ([208a667](https://github.com/majklovec/ctrlirl-coder/commit/208a66736ed90180ddfd0acaca8d1b8f674e7fff))

## [1.3.4](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.3...v1.3.4) (2026-11-27)


### Bug Fixes

* **ci:** ship release tarballs in pages bin ([b398c82](https://github.com/majklovec/ctrlirl-coder/commit/b398c82a48fc0a89a02cdc8bdbd48036b6837fce))

## [1.3.3](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.2...v1.3.3) (2026-11-27)


### Bug Fixes

* **ci:** ship release binaries in ci-mode ([e6e3ed1](https://github.com/majklovec/ctrlirl-coder/commit/e6e3ed1bdfc9c3234986ba828cd1af334da553ff))

## [1.3.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.1...v1.3.2) (2026-11-27)


### Bug Fixes

* **ci:** use relative key link in deb index ([eb9a08d](https://github.com/majklovec/ctrlirl-coder/commit/eb9a08d19cfef31b0655a696f952f8abfe590767))

## [1.3.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.3.0...v1.3.1) (2026-11-27)


### Bug Fixes

* **ci:** install apt-utils for apt-ftparchive ([d34ce39](https://github.com/majklovec/ctrlirl-coder/commit/d34ce3981fd6f54b87eac9d66b65acf73ec93f98))

# [1.3.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.13...v1.3.0) (2026-11-27)


### Features

* **ci:** sign the apt Release (InRelease/Release.gpg + shipped public key) ([d8ca942](https://github.com/majklovec/ctrlirl-coder/commit/d8ca9421bb1fb70424d6fe4a202f6900acc4f3e0))

## [1.2.13](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.12...v1.2.13) (2026-11-27)


### Bug Fixes

* **ci:** make Packages Filename: repo-root-relative — apt 404s the deb ([4b37e25](https://github.com/majklovec/ctrlirl-coder/commit/4b37e25ee301c39ac1766fe0358e9f7c0fce8dcd))

## [1.2.12](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.11...v1.2.12) (2026-11-27)


### Performance Improvements

* **ci:** run dist-amd64 + dist-arm64 in parallel ([79ca855](https://github.com/majklovec/ctrlirl-coder/commit/79ca85548bc41442b19e9bb06a2f3f54556f22d8))

## [1.2.11](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.10...v1.2.11) (2026-11-27)


### Bug Fixes

* **ci:** ship hash-less apt Release — apt 3.x skips the Packages index when ([7a160a0](https://github.com/majklovec/ctrlirl-coder/commit/7a160a078f53a05a318026d5859135f9d3cb8304))

## [1.2.10](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.9...v1.2.10) (2026-11-27)


### Bug Fixes

* **ci:** add SHA256 hash block to apt Release file ([6d001a1](https://github.com/majklovec/ctrlirl-coder/commit/6d001a1fdbc5b81735f7bde3b5e18de345eca793))

## [1.2.9](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.8...v1.2.9) (2026-11-27)


### Bug Fixes

* **ci:** canonical apt layout, main-only, fix scanpkg/redirect bugs ([8d141b7](https://github.com/majklovec/ctrlirl-coder/commit/8d141b76932383cb2bd247a7eaee6f87b8f429e8))

## [1.2.8](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.7...v1.2.8) (2026-11-27)


### Bug Fixes

* **ci:** pick latest release with .deb assets for main component ([7e0b3ae](https://github.com/majklovec/ctrlirl-coder/commit/7e0b3aed0f29c73d68a6590b0332840a00588234))

## [1.2.7](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.6...v1.2.7) (2026-11-27)


### Bug Fixes

* **ci:** read main component from published release assets, not run artifacts ([f1463e0](https://github.com/majklovec/ctrlirl-coder/commit/f1463e006ec01cdc6e9255fc410f9b7c5f638560))

## [1.2.6](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.5...v1.2.6) (2026-11-27)


### Bug Fixes

* **ci:** release proof = Release job success, not step outputs ([8157bda](https://github.com/majklovec/ctrlirl-coder/commit/8157bda6cb0c69e732f3ba0d7bd28a469a57ea1e))
* **ci:** sync branch+tags before semantic-release to prevent duplicate version bumps ([a4a529b](https://github.com/majklovec/ctrlirl-coder/commit/a4a529bb0cbd928b9a754b4e6c203ca672701001))

## [1.2.6](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.5...v1.2.6) (2026-11-27)


### Bug Fixes

* **ci:** release proof = Release job success, not step outputs ([8157bda](https://github.com/majklovec/ctrlirl-coder/commit/8157bda6cb0c69e732f3ba0d7bd28a469a57ea1e))

## [1.2.5](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.4...v1.2.5) (2026-11-27)


### Bug Fixes

* **ci:** key latest-release scan on Release job success ([0dfd3e9](https://github.com/majklovec/ctrlirl-coder/commit/0dfd3e90bdb70170fa4b5fc0e2032c6f0adc80eb))

## [1.2.4](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.3...v1.2.4) (2026-11-27)


### Bug Fixes

* **ci:** split repo artifact at correct depth (dist/ subdir) ([e3d608a](https://github.com/majklovec/ctrlirl-coder/commit/e3d608a8c117d9b374eca958c6fe2f2ffc1f276a))

## [1.2.3](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.2...v1.2.3) (2026-11-27)


### Bug Fixes

* **ci:** download release payloads by explicit name, not pattern ([ec9b455](https://github.com/majklovec/ctrlirl-coder/commit/ec9b45555854694273941576a607394246e6fe94))

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** .data on listWorkflowRuns, apt retry for transient 403/502 mirrors ([71e97e0](https://github.com/majklovec/ctrlirl-coder/commit/71e97e0133bf23020c28de39d9c6ab4c0c5fc3c7))
* **ci:** apt retry loop bash syntax + typed client .data ([f40c3bc](https://github.com/majklovec/ctrlirl-coder/commit/f40c3bcc9169344be655d9d90ba2301aa15efd6a))
* **ci:** artifact shadowing, deb version, split guard, arm64 CI deb ([faa9299](https://github.com/majklovec/ctrlirl-coder/commit/faa92993ddf73ee9e5ed9160503a793689347e46))
* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** robust API list extraction + libfile sed ([8312c99](https://github.com/majklovec/ctrlirl-coder/commit/8312c99269252e636698f9b388b04ceea6c21063))
* **ci:** rpath $ORIGIN under set -u + defensive API unwrap ([c5c5d82](https://github.com/majklovec/ctrlirl-coder/commit/c5c5d8214ee53c8c458f551e62caee472bd15321))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** .data on listWorkflowRuns, apt retry for transient 403/502 mirrors ([71e97e0](https://github.com/majklovec/ctrlirl-coder/commit/71e97e0133bf23020c28de39d9c6ab4c0c5fc3c7))
* **ci:** apt retry loop bash syntax + typed client .data ([f40c3bc](https://github.com/majklovec/ctrlirl-coder/commit/f40c3bcc9169344be655d9d90ba2301aa15efd6a))
* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** robust API list extraction + libfile sed ([8312c99](https://github.com/majklovec/ctrlirl-coder/commit/8312c99269252e636698f9b388b04ceea6c21063))
* **ci:** rpath $ORIGIN under set -u + defensive API unwrap ([c5c5d82](https://github.com/majklovec/ctrlirl-coder/commit/c5c5d8214ee53c8c458f551e62caee472bd15321))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** .data on listWorkflowRuns, apt retry for transient 403/502 mirrors ([71e97e0](https://github.com/majklovec/ctrlirl-coder/commit/71e97e0133bf23020c28de39d9c6ab4c0c5fc3c7))
* **ci:** apt retry loop bash syntax + typed client .data ([f40c3bc](https://github.com/majklovec/ctrlirl-coder/commit/f40c3bcc9169344be655d9d90ba2301aa15efd6a))
* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** rpath $ORIGIN under set -u + defensive API unwrap ([c5c5d82](https://github.com/majklovec/ctrlirl-coder/commit/c5c5d8214ee53c8c458f551e62caee472bd15321))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** .data on listWorkflowRuns, apt retry for transient 403/502 mirrors ([71e97e0](https://github.com/majklovec/ctrlirl-coder/commit/71e97e0133bf23020c28de39d9c6ab4c0c5fc3c7))
* **ci:** apt retry loop bash syntax + typed client .data ([f40c3bc](https://github.com/majklovec/ctrlirl-coder/commit/f40c3bcc9169344be655d9d90ba2301aa15efd6a))
* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** .data on listWorkflowRuns, apt retry for transient 403/502 mirrors ([71e97e0](https://github.com/majklovec/ctrlirl-coder/commit/71e97e0133bf23020c28de39d9c6ab4c0c5fc3c7))
* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.1...v1.2.2) (2026-11-27)


### Bug Fixes

* **ci:** merge step if-conditions into the step item (schema) ([1855184](https://github.com/majklovec/ctrlirl-coder/commit/18551848a869110ee2afbc411d9b07e0f044f4b5))
* **ci:** single workflow — version, dist, release, Pages in one ci.yml ([2c36c68](https://github.com/majklovec/ctrlirl-coder/commit/2c36c682509e74fb85232cb12802706fad085478)), closes [action-#release](https://github.com/action-/issues/release)

## [1.2.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.2.0...v1.2.1) (2026-11-27)


### Bug Fixes

* **ci:** Pages repo — one deploy carries main+main-ci+binaries, only successful releases ([173a3f3](https://github.com/majklovec/ctrlirl-coder/commit/173a3f3f189e23c2b508f96a2ee3d0088e8617b4))

# [1.2.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.1.2...v1.2.0) (2026-11-27)


### Bug Fixes

* **ci:** doc the stale-push release cancellation window; re-cut v1.2.0 ([6971e5e](https://github.com/majklovec/ctrlirl-coder/commit/6971e5ed8a0722977b51f2e596a0307fc2f168e5))


### Features

* **ci:** Pages index.html listing published .debs ([0c10063](https://github.com/majklovec/ctrlirl-coder/commit/0c10063d1f2b2725802b22cea1cbf8402cf2b3d0))

# [1.2.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.1.2...v1.2.0) (2026-11-27)


### Features

* **ci:** Pages index.html listing published .debs ([0c10063](https://github.com/majklovec/ctrlirl-coder/commit/0c10063d1f2b2725802b22cea1cbf8402cf2b3d0))

## [1.1.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.1.1...v1.1.2) (2026-11-27)


### Bug Fixes

* **ci:** upload-pages-artifact v5, deploy-pages v5 (Node 20 deprecation) ([f9a27c7](https://github.com/majklovec/ctrlirl-coder/commit/f9a27c7fe764c8dd6db4fbb2c2a6c4de33483fad))

## [1.1.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.1.0...v1.1.1) (2026-11-27)


### Bug Fixes

* **ci:** main component from Release runs without completion filter (push-run race) ([cbb3a3e](https://github.com/majklovec/ctrlirl-coder/commit/cbb3a3eeed76fbc1c4dbceca4e0939336591a4b6))

# [1.1.0](https://github.com/majklovec/ctrlirl-coder/compare/v1.0.3...v1.1.0) (2026-11-27)


### Features

* **ci:** action bumps (checkout/setup-go v7), Pages apt repo with main+main-ci components ([cc80f48](https://github.com/majklovec/ctrlirl-coder/commit/cc80f4879b265d0b8080b353d51762362af044d2))

## [1.0.3](https://github.com/majklovec/ctrlirl-coder/compare/v1.0.2...v1.0.3) (2026-11-27)


### Bug Fixes

* **ci:** no-bump commits skip release jobs (detect step, always()) ([3000b05](https://github.com/majklovec/ctrlirl-coder/commit/3000b05c0e1a8523f985965fee4b8bcbfc53e794))

## [1.0.2](https://github.com/majklovec/ctrlirl-coder/compare/v1.0.1...v1.0.2) (2026-11-26)


### Bug Fixes

* **ci:** 30s frame deadline for rotate-corners test, release ships binaries+debs both arches; v1.0.0 re-cut ([d292942](https://github.com/majklovec/ctrlirl-coder/commit/d2929423e424304af7fe85a95db18b25f69bca6d))

## [1.0.1](https://github.com/majklovec/ctrlirl-coder/compare/v1.0.0...v1.0.1) (2026-11-26)


### Bug Fixes

* **ci:** keep main-only gating on dist jobs after workflow cleanup ([7a3e659](https://github.com/majklovec/ctrlirl-coder/commit/7a3e659bf26ba4de344a23b6ceb59bb6fede5b02))

# 1.0.0 (2026-11-26)


### Bug Fixes

* **ci:** apt package removal, relative cgo paths, bun test guards ([7d46ee7](https://github.com/majklovec/ctrlirl-coder/commit/7d46ee749e4ee208d9b66411cd4a90371a802485))
* **ci:** GStreamer dev headers, missing arm64 plugin-base dev, Makefile set -e ([9933dd4](https://github.com/majklovec/ctrlirl-coder/commit/9933dd4926af06d2f5f10797e623647080b8bb74))
* **ci:** gstreamer1.0-x for textoverlay, skip CI perf probe, deb/deps ([9a4d3aa](https://github.com/majklovec/ctrlirl-coder/commit/9a4d3aafc2e1865193b2937781cf4e4199e2ed80))
* **ci:** skip 60fps SwiftShader perf tests in CI, qemu smoke best-effort ([db92c33](https://github.com/majklovec/ctrlirl-coder/commit/db92c3379c12613649cddfcdd576c25038a727f3))


### Features

* **ci:** semantic-release versioning, changelog, GitHub releases; drop Pages apt repo ([28db7df](https://github.com/majklovec/ctrlirl-coder/commit/28db7dfd2e75da9502b67d6ac17d40e1b0a20471)), closes [softprops/action-#release](https://github.com/softprops/action-/issues/release)

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.0.0 (Unreleased)

Initial port of the C `CtrlIRLCoder` live SRT encoder to Go: GStreamer
pipeline with a Go-owned CERALIVE SRT socket (SRTLA), adaptive bitrate
balancing (AIMD) with encoder/overlay/SRT-stall heuristics, multi-layer
scenes (video / image / text / browser layers + filters: hue, saturation,
colorbalance, gamma, hue-rotate, blur, sharpen), Bun/TypeScript bindings
with a WebSocket RPC bridge, deb packaging (amd64 + arm64 cross-compiled
against the CERALIVE SRT fork), and JSON-RPC 2.0 control API
(`system.*`, `scene.*`, `layer.*`, `filter.*`).
