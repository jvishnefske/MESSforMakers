# Tests

Black-box unit tests and Go native fuzz tests for the MESSforMakers packages.
SonarCloud analyses this directory as test code (`sonar.tests` in `sonar-project.properties`; `app_test.go` at the root holds the tests of package main).

    go test ./...                 # unit tests, plus one pass over each fuzz seed corpus

## Fuzz targets (tests/fuzz_test.go)

| Target | Input | Oracle |
| --- | --- | --- |
| `FuzzValidateSignup` | every signup form field | anything accepted meets every field rule; the date round-trips; membership option is 1-6 |
| `FuzzParseListQuery` | raw `/users` query string | page in 1..MaxPage, equal to the number given when valid; sort is "", name or dob |
| `FuzzIntOK` | string and bounds | result in bounds and equal to `strconv.Atoi` |
| `FuzzRequestSummary` | header name, credential, path, other header | credential headers always redacted; nothing escapes its log line |

Run one locally:

    go test ./tests -run '^$' -fuzz '^FuzzValidateSignup$' -fuzztime 60s

A failing input is saved under `tests/testdata/fuzz/<Target>/`; fix the bug, then
commit that file as a regression seed.

CI (`.github/workflows/fuzz.yml`) runs each target for 60 s on pull requests and
pushes to master, and for 10 minutes daily, keeping the generated corpus in the
Actions cache.
