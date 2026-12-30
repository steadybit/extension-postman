# Changelog

## v2.0.50

- fix: the run log no longer shows the values of the variables set in the "Environment" parameter or of the Postman environment's secret variables when the collection run prints them, e.g. in a URL or, with "Verbose", in the request headers and bodies
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)
- chore(deps): update newman's node-forge to 1.5.0 (CVE-2026-159117, CVE-2026-161164)

### Dependency updates

- github.com/cenkalti/backoff/v5 v5.0.3 (removed)
- github.com/klauspost/compress v1.20.5 → v1.21.0
- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19
- github.com/steadybit/extension-kit v1.13.4 → v1.13.7
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.47.0 → v1.48.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/sys v0.50.0 → v0.51.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)

## v2.0.49

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v2.0.48

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: the run error title says "failed with exit code", like the run log
- fix: the action description names the Postman API by its name
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v2.0.47

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: stop passing the unused token to ghcr-cleanup (#174)
- fix: --env-var values are masked in the logged newman command
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v2.0.46

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump the steadybit group with 2 updates
- chore(deps): bump newman's node-forge override to 1.4.3
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#166)
- ci: restart test environments without the deployer token (#172)
- ci: stop passing unused secrets to the shared workflow (#171)

## v2.0.45

- build(deps): update discovery_kit_sdk to v1.5.0
- chore(deps): bump golang.org/x/net to v0.62.0
- chore(deps): override qs and postman-request in the newman install (#164)
- feat: Run Collection shows Iterations right below the estimated duration, and its environment and run settings in the groups "Postman Environment" and "Run Settings" on platforms that support parameter groups
- feat: collections are discovered every 30m instead of every 3h (about 1,440 Postman API calls per month)
- feat: discover Postman collections every 30m instead of every 3h
- feat: show Iterations of Postman runs below the estimated duration
- feat: show the Postman environment and run settings in groups
- fix: Postman API errors include Postman's message; a warning is logged when less than 10% of the monthly call limit is left
- fix: a failing Postman API no longer removes all collections until the next discovery; the last discovered collections are kept and the discovery is retried with backoff
- fix: handle Postman API rate limits and include Postman's error message
- fix: keep Postman collections and retry discovery when the Postman API fails
- fix: rate-limited Postman API calls are retried after Postman's requested delay, or fail fast if that exceeds the request budget; an exhausted monthly call limit is reported instead of retried
- fix: read every RateLimit header value Postman sends

## v2.0.44

- chore(deps): override node-forge to 1.4.1, drop stale trivyignore entries

## v2.0.43

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit

## v2.0.42

- fix: remove npm from the runtime image (#158)

## v2.0.41

- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): force handlebars 4.7.10 in the bundled newman via npm overrides
- chore: ignore unfixed node-forge, braces and http-cache-semantics CVEs

## v2.0.40

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v2.0.39

- chore(deps): bump bundled npm to 12.1.0 (#156)

## v2.0.38

- Add OpenTelemetry tracing support
- Update dependencies

## v2.0.37

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- fix: bound Postman API calls to the request budget the agent advertises (#154)
- fix: refuse to start when a required parameter is set but empty

## v2.0.36

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- build(deps): bump golang from 1.26-alpine to 1.27-alpine
- test(e2e): wait for the run and assert its artifacts

## v2.0.35

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#146)

## v2.0.34

- feat: support filtering targets out of discovery

## v2.0.33

- chore(deps): update dependencies
- fix: bump bundled npm to 11.18.0 to resolve tar and brace-expansion CVEs

## v2.0.32

- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v2.0.31

- chore(deps): bump go to 1.26.5 (#144)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#145)

## v2.0.30

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/extension-kit
- chore: add Claude Code workflows (#137)
- chore: normalize dependabot-auto-merge workflow to the standard version (#140)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: authenticate against the Postman API with the `X-API-Key` header and download the collection/environment in-process instead of embedding the API key in the newman command line and serialized action state (prevents leaking the key via `ps`/`/proc/<pid>/cmdline`)
- fix: resolve data race on the process exit code (#139)
- fix: resolve the data race on the newman process exit code between the process-reaping goroutine and the status/stop handlers (via `extcmd.CmdState.Wait`/`ExitCode`)
- fix: stop leaking Postman API key via newman command line (#138)
- fix: write newman reports into a unique per-execution working directory (mode 0700) and remove it on stop, instead of timestamped world-readable files in `/tmp` that could collide between concurrent runs and were never cleaned up

## v2.0.29

- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#132)
- chore(deps): update npm in container (#134)

## v2.0.28

- build(deps): bump node from 25-alpine to 26-alpine
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v2.0.27

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v2.0.26

- Bump Go to 1.26.3
- Update dependencies

## v2.0.25

- Bump Go to 1.25.9

## v2.0.24

- Support if-none-match for the extension list endpoint
- Update dependencies

## v2.0.23

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v2.0.22

- Update dependencies

## v2.0.21

- Update dependencies

## v2.0.20

- Update dependencies

## v2.0.19

- Update dependencies

## v2.0.18

- Update dependencies

## v2.0.17

- Update dependencies

## v2.0.16

- Updated dependencies

## v2.0.15

- Updated dependencies

## v2.0.14

- Dummy Release to test creating a GitHub Release

## v2.0.13

- Updated dependencies
- Added a label for the postman collection name target attribute

## v2.0.12

- Updated dependencies

## v2.0.11

- Fix Postman API access

## v2.0.10

- Updated dependencies

## v2.0.9

- update dependencies (CVE-2024-21538)

## v2.0.8

- update dependencies
- Use uid instead of name for user statement in Dockerfile

## v2.0.7

- Update newman dependency

## v2.0.6

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v2.0.5

- update dependencies

## v2.0.4

- Update dependencies (go 1.22)
- Node 18.20.2 - [CVE-2024-27980](https://www.cve.org/CVERecord?id=CVE-2024-27980)

## v2.0.3

- update dependencies

## v2.0.2

- update dependencies

## v2.0.1

- update dependencies

## v2.0.0

- Breaking Changes
- Configure ApiKey in the extension configuration
- Discovery of Postman Collections
- Support for Postman Environments to select the correct environment for the collection by name
- Use a Postman Collection a target for the action

## v1.5.8

- Update dependencies

## v1.5.7

- Update dependencies

## v1.5.6

- Added `pprof` endpoints for debugging purposes
- Update dependencies

## v1.5.4

- update dependencies
- added https_proxy support documentation

## v1.5.3

- migration to new unified steadybit actionIds and targetTypes

## v1.5.2

- update dependencies

## v1.5.1

 - Fail on assertion and request failures, error out on other errors

## v1.5.0

 - Update dependencies
 - Refactored to use action-kit-sdk

## v1.4.1

 - Renamed the action, removed the `(extension)`

## v1.4.0

 - Print build information on extension startup.

## v1.3.0

 - Support creation of a TLS server through the environment variables `STEADYBIT_EXTENSION_TLS_SERVER_CERT` and `STEADYBIT_EXTENSION_TLS_SERVER_KEY`. Both environment variables must refer to files containing the certificate and key in PEM format.
 - Support mutual TLS through the environment variable `STEADYBIT_EXTENSION_TLS_CLIENT_CAS`. The environment must refer to a comma-separated list of files containing allowed clients' CA certificates in PEM format.

## v1.2.0

- Support for the `STEADYBIT_LOG_FORMAT` env variable. When set to `json`, extensions will log JSON lines to stderr.

## v1.1.3

 - Define language-related environment variables in Docker image for consistency to the original `postman/newman` Docker image.

## v1.1.2

 - The `postman/newman` Docker image does not support the linux/arm64 platform.

## v1.1.1
 - Improved error handling

## v1.1.0

 - The log level can now be configured through the `STEADYBIT_LOG_LEVEL` environment variable.

## v1.0.0

 - Initial release
