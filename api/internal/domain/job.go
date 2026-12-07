package domain

type JobKind string

const (
	JobKindRun      JobKind = "run"
	JobKindFindings JobKind = "findings"
	JobKindSummary  JobKind = "summary"
	JobKindExport   JobKind = "export"
)

type Job struct {
	Kind JobKind
	ID   int64
}
