# FGA Language

ANTLR Grammar for the FGA DSL and parser from and to the FGA JSON Syntax

[![@fga/syntax-transformer on npm](https://img.shields.io/npm/v/%40fga%2Fsyntax-transformer/beta?label=%40fga%2Fsyntax-transformer&style=flat-square)](https://www.npmjs.com/package/@fga/syntax-transformer)
[![GitHub Release](https://img.shields.io/github/v/release/fga/language?include_prereleases&filter=pkg%2Fgo%2Fv*&label=go%20release)](https://github.com/revotech-group/fga-language/tree/main/pkg/go)
[![fga-language on Maven Central](https://img.shields.io/maven-central/v/dev.fga/fga-language?style=flat-square&label=maven-central)](https://central.sonatype.com/artifact/dev.fga/fga-language)

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](./LICENSE)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Ffga%2Flanguage.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Ffga%2Flanguage?ref=badge_shield)
[![Join our community](https://img.shields.io/badge/slack-cncf_%23fga-40abb8.svg?logo=slack)](https://fga.dev/community)
[![Twitter](https://img.shields.io/twitter/follow/fga?color=%23179CF0&logo=twitter&style=flat-square "@fga on Twitter")](https://twitter.com/fga)

## Table of Contents

- [About FGA](#about)
- [Resources](#resources)
- [Packages](#packages)
- [About This Repo](#about-this-repo)
- [CLI](#cli)
- [Community Parsers](#community-parsers)
- [Contributing](#contributing)
- [License](#license)

## About

[FGA](https://fga.dev) is an open source Fine-Grained Authorization solution inspired by [Google's Zanzibar paper](https://research.google/pubs/pub48190/). It was created by the FGA team at [Auth0](https://auth0.com) based on [Auth0 Fine-Grained Authorization (FGA)](https://fga.dev), available under [a permissive license (Apache-2)](https://github.com/fga/rfcs/blob/main/LICENSE) and welcomes community contributions.

FGA is designed to make it easy for application builders to model their permission layer, and to add and integrate fine-grained authorization into their applications. FGA’s design is optimized for reliability and low latency at a high scale.

## Resources

- [FGA Documentation](https://fga.dev/docs)
- [FGA API Documentation](https://fga.dev/api/service)
- [Twitter](https://twitter.com/fga)
- [FGA Community](https://fga.dev/community)
- [Zanzibar Academy](https://zanzibar.academy)
- [Google's Zanzibar Paper (2019)](https://research.google/pubs/pub48190/)

## Packages

| Packages | Package Manager                                                                                                                                                                                                               | Docs                          |
| -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- |
| JS       | [![@fga/syntax-transformer on npm](https://img.shields.io/npm/v/%40fga%2Fsyntax-transformer/beta?label=%40fga%2Fsyntax-transformer&style=flat-square)](https://www.npmjs.com/package/@fga/syntax-transformer) | [README](/pkg/js/README.md)   |
| Go       | [![GitHub Release](https://img.shields.io/github/v/release/fga/language?include_prereleases&filter=pkg%2Fgo%2Fv*&label=fga-language)](https://github.com/revotech-group/fga-language/tree/main/pkg/go)                           | [README](/pkg/go/README.md)   |
| Java     | [![fga-language on Maven Central](https://img.shields.io/maven-central/v/dev.fga/fga-language?style=flat-square&label=fga-language)](https://central.sonatype.com/artifact/dev.fga/fga-language)      | [README](/pkg/java/README.md) |

## About This Repo

This repo contains everything needed to interact with the FGA Authorization Models schema versions 1.1+, in multiple languages (currently, Go and JS are supported).

| Feature    | Implemented in ANTLR                                                     |
| ---------- | ------------------------------------------------------------------------ |
| Basic DSL  | ✅                                                                       |
| Nesting    | ✅ (partial, see [#113](https://github.com/revotech-group/fga-language/issues/113)) |
| Conditions | ✅                                                                       |

| Feature                                               | Go                                                                     | JS                                                                                                      | Java         |
| ----------------------------------------------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------ |
| Transformer from the DSL to JSON and from JSON to DSL | ✅                                                                     | ✅                                                                                                      | ✅           |
| Syntactic Model Validations                           | ✅                                                                     | ✅                                                                                                      | ✅           |
| Schema 1.0                                            | ❌                                                                     | ❌ (supported in [v0.1.6](https://www.npmjs.com/package/@fga/syntax-transformer/v/0.1.6) and below) | ❌           |
| Schema 1.1                                            | ✅                                                                     | ✅ (supported in [v0.2.0](https://www.npmjs.com/package/@fga/syntax-transformer) and above)         | ✅           |
| Schema 1.2 (Modular Models)                           | ✅                                                                     | ✅                                                                                                      | ✅           |
| Semantic Model Validations                            | ❌ (planned, see [#99](https://github.com/revotech-group/fga-language/issues/99)) | ✅                                                                                                      | ✅           |
| Graphing & Utility Methods                            | ❌ (planned)                                                           | ❌ (planned)                                                                                            | ❌ (planned) |

## CLI

Use the [FGA CLI](https://github.com/fga/cli)

## Community Parsers

| Repo                                                                         | License                                                                            | Maintainers                                                                           | Language                                  | Schema v1.0                                                                 | Schema v1.1                                                                                          | Package Managers                                                                                                                                                                                                                                                                                               | Other Links                                                                                                                    |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ----------------------------------------- | --------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| [fga language (syntax-transformer)](https://github.com/revotech-group/fga-language) | [Apache-2.0](https://github.com/revotech-group/fga-language/blob/main/LICENSE)                | [@fga](https://github.com/orgs/fga/people)                                    | ANTLR (Go and Typescript implementations) | <[0.1.5](https://www.npmjs.com/package/@fga/syntax-transformer/v/0.1.5) | Yes (v0.0.8+)                                                                                        | [![npm:@fga/syntax-transformer](https://img.shields.io/npm/v/@fga/syntax-transformer.svg?style=flat)](https://www.npmjs.com/package/@fga/syntax-transformer) - ![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/fga/language?label=go)                                |                                                                                                                                |
| [fga-dsl-parser](https://github.com/maxmindlin/fga-dsl-parser)       | [Apache-2.0](https://github.com/maxmindlin/fga-dsl-parser/blob/master/LICENSE) | [@maxmindlin](https://github.com/maxmindlin) - [@dblclik](https://github.com/dblclik) | Rust                                      | Yes                                                                         | No                                                                                                   | [![crates:fga-dsl-parser](https://img.shields.io/crates/v/fga-dsl-parser.svg?style=flat)](https://crates.io/crates/fga-dsl-parser)[![pypi:fga-dsl-parser-python](https://img.shields.io/pypi/v/fga-dsl-parser-python.svg?style=flat)](https://pypi.org/project/fga-dsl-parser-python/) | [WASM](https://github.com/dblclik/fga-dsl-parser-wasm) - [Python](https://github.com/maxmindlin/fga-dsl-parser-python) |
| [fga-rs](https://github.com/iammathew/fga-rs)                        | [Apache-2.0](https://github.com/iammathew/fga-rs/blob/main/LICENSE.md)         | [@iammathew](https://github.com/iammathew)                                            | Rust                                      | Yes                                                                         | No                                                                                                   |                                                                                                                                                                                                                                                                                                                |                                                                                                                                |
| [fga-dsl-parser](https://github.com/craigpastro/fga-dsl-parser)      | [Apache-2.0](https://github.com/craigpastro/fga-dsl-parser/blob/main/LICENSE)  | [@craigpastro](https://github.com/craigpastro)                                        | ANTLR & Go                                | Yes                                                                         | Partial (requires self). [Supports nesting](https://github.com/fga/syntax-transformer/issues/34) | ![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/craigpastro/fga-dsl-parser?label=go)                                                                                                                                                                                             |                                                                                                                                |

## Community Wrapper

| Repo                                                                  | License                                                                 | Maintainers                                        | Language   | Schema v1.0 | Schema v1.1 | Package Managers                                                                                                                                                           | Other Links |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------- | -------------------------------------------------- | ---------- | ----------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------- |
| [fga cli](https://github.com/fga/cli)                             | [Apache-2.0](https://github.com/fga/cli/blob/main/LICENSE)          | [@fga](https://github.com/orgs/fga/people) | Go         | No          | Yes         | ![GitHub release (latest SemVer)](https://img.shields.io/github/v/release/fga/cli?label=go)                                                                            |             |
| [fga-transformer-cli](https://github.com/ozee-io/fga-transformer-cli) | [MIT](https://github.com/ozee-io/fga-transformer-cli/blob/main/LICENSE) | [@ozee-io](https://github.com/orgs/ozee-io/people) | Javascript | Yes         | Yes         | [![npm:@fga/syntax-transformer](https://img.shields.io/npm/v/@ozee-io/fga-transformer-cli.svg?style=flat)](https://www.npmjs.com/package/@ozee-io/fga-transformer-cli) |             |

## Contributing

See [CONTRIBUTING](https://github.com/fga/.github/blob/main/CONTRIBUTING.md).

## Author

[FGA](https://github.com/fga)

## License

This project is licensed under the Apache-2.0 license. See the [LICENSE](https://github.com/revotech-group/fga-language/blob/main/LICENSE) file for more info.
