# Release Notes

All notable changes to this project are automatically documented in this file from Conventional Commits.

- - -
## [v5.4.0](https://github.com/dustedcodes/blog/compare/90ef7a2e2d6e06f6704400e73e1201b86792e652..v5.4.0) - 2026-12-31
#### Features
- add blog post "Universities are already dead. You just haven't noticed yet." - ([e40ba7c](https://github.com/dustedcodes/blog/commit/e40ba7ccfec783644b7b5fbaa61ab37f82b8f764)) - Dustin Moris Gorski
#### Documentation
- add banner to README - ([c94edbb](https://github.com/dustedcodes/blog/commit/c94edbb84fcb423f64ef2d9e697786a0755e15e2)) - Dustin Moris Gorski

- - -

## [v5.3.0](https://github.com/dustedcodes/blog/compare/f154135597f8b905644182732c0b71633b2fb6d1..v5.3.0) - 2026-12-22
#### Features
- serve local CDN media in development mode - ([a62e62b](https://github.com/dustedcodes/blog/commit/a62e62bf2a43f29f90280494c9e3f06fa63b5e11)) - Dustin Moris Gorski
- add blog post "We planned an air-to-water heat pump, then chose air-to-air instead" - ([f154135](https://github.com/dustedcodes/blog/commit/f154135597f8b905644182732c0b71633b2fb6d1)) - Dustin Moris Gorski

- - -

## [v5.2.0](https://github.com/dustedcodes/blog/compare/26a27b9afecd19dd6e41b213567eb36785a7a0a2..v5.2.0) - 2026-12-20
#### Features
- replace Twitter/Yammer/Tumblr share links with X, Teams, Slack and Bluesky - ([0678ef6](https://github.com/dustedcodes/blog/commit/0678ef6a747c871bd50b25f679c2ff85cb6b6f39)) - Dustin Moris Gorski
#### Bug Fixes
- (**web**) update hire page dustin-macbook illustration - ([ba16b41](https://github.com/dustedcodes/blog/commit/ba16b41f5da6230c695bbf8a939f1222c7dccaff)) - Dustin Moris Gorski
#### Documentation
- require fix commits for changes to existing blog posts - ([8a07b3b](https://github.com/dustedcodes/blog/commit/8a07b3bb980a14a406a8b1afd91f707a4ab3d180)) - Dustin Moris Gorski
- fix spelling and grammar in older blog posts - ([26a27b9](https://github.com/dustedcodes/blog/commit/26a27b9afecd19dd6e41b213567eb36785a7a0a2)) - Dustin Moris Gorski

- - -

## [v5.1.0](https://github.com/dustedcodes/blog/compare/e25b38d311eb0c38cd5fd36aa11e7c44f986cd99..v5.1.0) - 2026-12-20
#### Features
- add blog post "Pull the plug on pull requests, tip the tokens" - ([a058011](https://github.com/dustedcodes/blog/commit/a0580112e71d52d40917f53e8701fa588e66616e)) - Dustin Moris Gorski

- - -

## [v5.0.2](https://github.com/dustedcodes/blog/compare/87aaeb36eb0d1b0c4bb9d89443e43bef22365340..v5.0.2) - 2026-12-18
#### Bug Fixes
- (**web**) replace default social preview banner with 1280x640 redraw - ([4b9eedf](https://github.com/dustedcodes/blog/commit/4b9eedffab637fc252628dd19d9d7e56fb346ee2)) - Dustin Moris Gorski
#### Documentation
- trim AGENTS.md boilerplate and format package invariants - ([57b9ae8](https://github.com/dustedcodes/blog/commit/57b9ae877e95868293a03adc4a560b590e67a648)) - Dustin Moris Gorski
- trim AGENTS.md of library rules and duplicated build steps - ([113a334](https://github.com/dustedcodes/blog/commit/113a334eb1d2143582f25e0ea03729545fe26e4a)) - Dustin Moris Gorski
#### Refactoring
- use go-pkg conditional and digest packages - ([87aaeb3](https://github.com/dustedcodes/blog/commit/87aaeb36eb0d1b0c4bb9d89443e43bef22365340)) - Dustin Moris Gorski

- - -

## [v5.0.1](https://github.com/dustedcodes/blog/compare/126e5754393ed59d55148080088ab645c9cc7c0c..v5.0.1) - 2026-12-17
#### Bug Fixes
- center page headings on small screens - ([126e575](https://github.com/dustedcodes/blog/commit/126e5754393ed59d55148080088ab645c9cc7c0c)) - Dustin Moris Gorski

- - -

## [v5.0.0](https://github.com/dustedcodes/blog/compare/8543c4ae6eac4017fd289ec7209fce4e81bcce1f..v5.0.0) - 2026-12-16
#### Features
- add page descriptions, canonical URLs and article Open Graph metadata - ([025b5fa](https://github.com/dustedcodes/blog/commit/025b5faebc6a6fe42d85ed919db5dbc950f30f32)) - Dustin Moris Gorski
- ![BREAKING](https://img.shields.io/badge/BREAKING-red) fail closed to production, add ETag revalidation and CSP, remove Disqus - ([5a2cd9e](https://github.com/dustedcodes/blog/commit/5a2cd9e1476a7dc553a48abff21a7e7e84f26576)) - Dustin Moris Gorski
- ![BREAKING](https://img.shields.io/badge/BREAKING-red) add /livez and /readyz probes and JSON /version build metadata - ([c1a7d61](https://github.com/dustedcodes/blog/commit/c1a7d61e80f1199c0a6561727503348739fbb971)) - Dustin Moris Gorski
- upgrade to go-pkg v0.2.0, ServeMux routing, and go-template standards - ([9adf111](https://github.com/dustedcodes/blog/commit/9adf1119ff0a8116ba0377ab5c5b616af02c17ca)) - Dustin Moris Gorski
#### Bug Fixes
- sync npm lock file with npm 11.21 so npm ci succeeds on Node 26 - ([838a9f3](https://github.com/dustedcodes/blog/commit/838a9f3efbb5abfdbee66dc87ca361bff612aec1)) - Dustin Moris Gorski
#### Performance Improvements
- serve pre-rendered feeds and sitemap with ETags and precompute blog listings - ([5ce3aad](https://github.com/dustedcodes/blog/commit/5ce3aad0d8cd2a24a44fd60509a48c0967966a09)) - Dustin Moris Gorski
#### Documentation
- rewrite README for external readers and document environment variables - ([08e27ce](https://github.com/dustedcodes/blog/commit/08e27ce1c07e4e25eb0f0f3288e2ef479ff1d7f2)) - Dustin Moris Gorski

- - -

