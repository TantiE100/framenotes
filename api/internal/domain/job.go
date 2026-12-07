package domain

type JobKind string

const (
	JobKindProcessVersion JobKind = "process_version"
	JobKindGenerateTasks  JobKind = "generate_tasks"
	JobKindVerifyTask     JobKind = "verify_task"
)

type Job struct {
	Kind JobKind
	ID   int64
}
