# Flush Plan

Batch timestamped jobs by size and maximum waiting time.

**Go 1.22+** · Standard library · Streaming batches

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers both flush conditions. To try your own data, send one JSON object to standard input.

```json
{"times":[0,1,2,7,7],"size":2,"wait":5}
```

The result is written to standard output.

```json
[[0,1],[2],[7,7]]
```

## How it works

Times are nonnegative integers in a shared unit. A job exactly at the deadline starts a new batch. Each output group contains arrival times in original order. Any tail is flushed at end of input.

Read [the implementation](batches.go) and [the test cases](batches_test.go) together. The tests also cover no jobs and an invalid batch size. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Include the flush timestamp and the trigger for each batch.
