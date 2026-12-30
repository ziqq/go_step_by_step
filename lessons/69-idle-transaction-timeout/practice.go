package main

type txFailure string

const (
	failureNone            txFailure = "none"
	failureIdleTimeout     txFailure = "idle_timeout"
	failureQueryCanceled   txFailure = "query_canceled"
	failureLockUnavailable txFailure = "lock_unavailable"
	failureContextCanceled txFailure = "context_canceled"
	failureContextDeadline txFailure = "context_deadline"
	failureUnknown         txFailure = "unknown"
)

func classifyTxFailure(err error) txFailure {
	return failureUnknown // TODO: distinguish the error types used by the reporting code.
}
