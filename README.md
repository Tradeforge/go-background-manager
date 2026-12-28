# `go.tradeforge.dev/background`

[![Tests][badge-tests]][workflow-tests] [![codecov][badge-codecov]][codecov-dashboard]

> A package that keeps track of goroutines and allows you to wait for them to finish when it's time to shut down your application.

## Purpose

In a Go application, there's often the need for background goroutines. These goroutines can be used for various purposes, but this library is focused on managing goroutines that are used for background tasks with nearly infinite lifetimes. These tasks are often used for things like periodic cleanup, background processing, or long-running connections.

This library makes that management process easier by combining the retrier resiliency pattern implemented by the [eapache/go-resiliency](https://github.com/eapache/go-resiliency) package with a pooler from the wonderful [sourcegraph/conc](https://github.com/sourcegraph/conc) library.

A typical example in production code might be a background task that periodically checks for new data in a queue and processes it. When the application is shutting down, it's important to wait for all these background tasks to finish before the process exits. This library provides a way to do that and a bit more on top of it.

## Installation

```sh
go get go.tradeforge.dev/background
```

## Usage

```go
package main

import (
	"context"
	"fmt"

	"go.tradeforge.dev/background/manager"

func main() {
	ctx := context.Background()
	// Create a new manager.
	// The manager will cancel its context and all its tasks if any of the tasks returns an error.
	// The manager will return the first error encountered by any of its tasks.
	backgroundManager := manager.New(ctx, manager.WithCancelOnError(), manager.WithFirstError())
	//nolint
	backgroundManager.Run(
		func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(2 * time.Second):
				// Fail after 2 seconds.
				return context.DeadlineExceeded
			}
		},
	)
	backgroundManager.Run(
		func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Second):
				fmt.Printf("This won't be executed\n")
			}
		},
	)
	if err := backgroundManager.Wait(); err != nil {
		//nolint
		fmt.Printf("Error: %v\n", err) // Output: Error: context deadline exceeded
	}
)

```

## Review before CI

After pushing your branch to this repository, open a draft with the
`draft-first` label. Enter the title and description when prompted.

```sh
gh pr create --draft --label draft-first --base main
```

Adding the label later cannot stop a run in progress. Forks
and unenrolled PRs keep their usual checks. Each push cancels older PR
runs separately in **CI** and **Tests**.

Both workflows run **Review admission** on an enrolled draft. The Go
jobs skip and GitHub may show raw expressions for their names. Allow
two 15-minute review cycles plus review time for the bot to check the
commit, base, ticket and feedback and mark the draft ready.

Find the Ready event from `tradeforge-reviewer[bot]` in the PR timeline.
In GitHub Actions, confirm that the bot triggered both **CI** and **Tests**
after that event and that each run’s commit SHA matches the review.
In **CI**, **Lint** must pass before **Run Go test**
starts. In **Tests**, **tests** runs independently with `make test` and
the Codecov upload. A green draft run alone does not verify the code.
A maintainer still merges the PR.

Each job rechecks enrollment and authorization before checking out PR
code, including on **Re-run failed jobs**. If authorization expires while
a job is queued, it stops before checkout. Wait for the bot’s CI authorization
comment on the current commit. Check its expiry, then choose **Re-run all
jobs** in each affected workflow. Wait for fresh
authorization if it expired. If `main` advanced, update the branch or push
a new commit first. A retry keeps the original base. Wait for the new
authorization and retry all jobs on the new runs.

If the draft stays open, check findings, ticket context and conflicts.
Ask a maintainer to verify both workflow pins after a clean review.
Automatic Ready does not repeat after conversion back to draft.
To use ordinary CI, remove the label while the PR is a draft and mark
it ready manually.

Run the verifier and workflow tests locally with Node.js 24 and npm.

```sh
cd .github/ci
npm ci --ignore-scripts --no-audit --no-fund
node --test ./*.test.mjs
```

## License

See the [LICENSE](LICENSE) file for details.

[badge-tests]: https://github.com/tradeforge/go-background-manager/actions/workflows/test.yaml/badge.svg
[workflow-tests]: https://github.com/tradeforge/go-background-manager/actions/workflows/test.yaml
[badge-codecov]: https://codecov.io/gh/Tradeforge/go-background-manager/graph/badge.svg?token=TNCCWBG5YD
[codecov-dashboard]: https://codecov.io/gh/Tradeforge/go-background-manager
