package domain

import (
	"fmt"
	"slices"
	"time"
)

const (
	WaveformPeaks   = 1000
	posterPercent   = 10
	millisPerSecond = 1000
)

var (
	ErrVersionNotFound   = notFound("La versión no existe.").WithCode("version_not_found")
	ErrVersionNotLatest  = conflict("Solo la última versión admite cambios.").WithCode("version_not_latest")
	ErrVersionNotReady   = conflict("La versión todavía se está procesando.").WithCode("version_processing")
	ErrVersionApproved   = conflict("La versión ya fue aprobada.").WithCode("version_approved")
	ErrRoundClosed       = conflict("La ronda ya está cerrada.").WithCode("round_closed")
	ErrDecisionInvalid   = invalid("La decisión debe ser pedir cambios o aprobar.").WithField("decision")
	ErrDecisionNoChanges = conflict("Para pedir cambios hace falta al menos un comentario nuevo o una tarea abierta.").WithCode("no_changes_to_request")
	ErrUploadMissing     = invalid("Elige un archivo de video.").WithField("file")
	ErrUploadEmpty       = invalid("El archivo está vacío.").WithField("file")
	ErrUploadTooLarge    = invalid(fmt.Sprintf("El archivo supera %d GB.", UploadMaxBytes>>30)).WithField("file")
	ErrFrameOutOfRange   = invalid("El cuadro no está dentro de la duración de la versión.").WithField("frame")
	ErrTasksNotRetryable = conflict("Las tareas no fallaron, no hace falta reintentar.").WithCode("tasks_not_retryable")
	ErrMediaMissing      = notFound("El archivo no está disponible.").WithCode("media_missing")

	ErrProcessingSave       = unavailable("No se pudo guardar el archivo subido.")
	ErrProcessingUnreadable = unavailable("No se pudo leer el archivo: está dañado o no es un video.")
	ErrProcessingNormalize  = unavailable("No se pudo preparar el video para reproducirlo.")
	ErrProcessingPoster     = unavailable("No se pudo generar la portada del video.")
	ErrProcessingWaveform   = unavailable("No se pudo calcular la forma de onda del audio.")
	ErrProcessingAudio      = unavailable("No se pudo extraer el audio del video.")
	ErrProcessingTranscribe = unavailable("No se pudo transcribir el audio del video.")
)

type VersionStatus string

const (
	VersionStatusProcessing VersionStatus = "processing"
	VersionStatusReady      VersionStatus = "ready"
	VersionStatusFailed     VersionStatus = "failed"
)

type Decision string

const (
	DecisionNone             Decision = ""
	DecisionChangesRequested Decision = "changes_requested"
	DecisionApproved         Decision = "approved"
)

func (d Decision) Valid() bool {
	return d == DecisionChangesRequested || d == DecisionApproved
}

type TasksStatus string

const (
	TasksStatusNone       TasksStatus = ""
	TasksStatusGenerating TasksStatus = "generating"
	TasksStatusReady      TasksStatus = "ready"
	TasksStatusFailed     TasksStatus = "failed"
)

type FrameRate struct {
	Num int
	Den int
}

type VersionMedia struct {
	DurationMs int64
	FrameRate  FrameRate
	Width      int
	Height     int
	HasAudio   bool
}

type Version struct {
	ID          int64
	ProjectID   int64
	Number      int
	Status      VersionStatus
	Failure     string
	Media       VersionMedia
	Waveform    []float64
	Decision    Decision
	DecidedBy   string
	DecidedAt   *time.Time
	TasksStatus TasksStatus
	CreatedAt   time.Time
	ReadyAt     *time.Time
}

type VersionPermissions struct {
	Comment        bool
	RequestChanges bool
	Approve        bool
	Confirm        bool
	RetryTasks     bool
}

type VersionDetail struct {
	Version     Version
	IsLatest    bool
	NewComments int
	OpenTasks   int
	Permissions VersionPermissions
}

type VersionView struct {
	Detail VersionDetail
	Upload bool
}

func (r FrameRate) Valid() bool {
	return r.Num > 0 && r.Den > 0
}

func (r FrameRate) FrameToMs(frame int) int64 {
	if !r.Valid() {
		return 0
	}
	numerator := int64(frame) * millisPerSecond * int64(r.Den)
	return (numerator + int64(r.Num)/2) / int64(r.Num)
}

func (v Version) ContainsFrame(frame int) bool {
	return v.Media.FrameRate.Valid() && frame >= 0 && v.Media.FrameRate.FrameToMs(frame) < v.Media.DurationMs
}

func (v Version) ContainsMs(atMs int64) bool {
	return atMs >= 0 && atMs < v.Media.DurationMs
}

func (m VersionMedia) PosterMs() int64 {
	return m.DurationMs * posterPercent / 100
}

func ValidateUploadSize(size int64) error {
	switch {
	case size <= 0:
		return ErrUploadEmpty
	case size > UploadMaxBytes:
		return ErrUploadTooLarge
	}
	return nil
}

func LatestVersion(versions []Version) *Version {
	var latest *Version
	for i := range versions {
		if versions[i].Status == VersionStatusFailed {
			continue
		}
		if latest == nil || versions[i].Number > latest.Number {
			latest = &versions[i]
		}
	}
	return latest
}

func NextVersionNumber(versions []Version) int {
	if latest := LatestVersion(versions); latest != nil {
		return latest.Number + 1
	}
	return 1
}

func PreviousVersion(versions []Version, number int) *Version {
	var previous *Version
	for i := range versions {
		if versions[i].Status == VersionStatusFailed || versions[i].Number >= number {
			continue
		}
		if previous == nil || versions[i].Number > previous.Number {
			previous = &versions[i]
		}
	}
	return previous
}

func CurrentVersions(versions []Version, actor Actor) []Version {
	chosen := map[int]Version{}
	for _, version := range versions {
		held, found := chosen[version.Number]
		replaces := !found || (held.Status == VersionStatusFailed && (version.Status != VersionStatusFailed || version.ID > held.ID))
		if replaces {
			chosen[version.Number] = version
		}
	}
	current := make([]Version, 0, len(chosen))
	for _, version := range chosen {
		if version.Status == VersionStatusFailed && !actor.IsEditor() {
			continue
		}
		current = append(current, version)
	}
	slices.SortFunc(current, func(a, b Version) int { return a.Number - b.Number })
	return current
}

func EnsureOpenRound(version Version, isLatest bool) error {
	switch {
	case version.Status == VersionStatusFailed:
		return ErrVersionNotFound
	case version.Status == VersionStatusProcessing:
		return ErrVersionNotReady
	case !isLatest:
		return ErrVersionNotLatest
	case version.Decision == DecisionApproved:
		return ErrVersionApproved
	case version.Decision == DecisionChangesRequested:
		return ErrRoundClosed
	}
	return nil
}

func ValidateDecision(decision Decision, newComments, openTasks int) error {
	switch {
	case !decision.Valid():
		return ErrDecisionInvalid
	case decision == DecisionChangesRequested && newComments == 0 && openTasks == 0:
		return ErrDecisionNoChanges
	}
	return nil
}

func NewVersionPermissions(actor Actor, version Version, isLatest bool, newComments, openTasks int) VersionPermissions {
	open := EnsureOpenRound(version, isLatest) == nil
	reviewing := actor.IsReviewer() && open
	return VersionPermissions{
		Comment:        reviewing,
		RequestChanges: reviewing && newComments+openTasks > 0,
		Approve:        reviewing,
		Confirm:        reviewing,
		RetryTasks: actor.IsEditor() && isLatest && version.Status == VersionStatusReady &&
			version.Decision == DecisionChangesRequested && version.TasksStatus == TasksStatusFailed,
	}
}

func FlatWaveform() []float64 {
	return make([]float64, WaveformPeaks)
}

func NormalizeWaveform(peaks []float64) ([]float64, error) {
	if len(peaks) != WaveformPeaks {
		return nil, ErrProcessingWaveform
	}
	normalized := make([]float64, len(peaks))
	for i, peak := range peaks {
		switch {
		case peak != peak || peak < 0:
			normalized[i] = 0
		case peak > 1:
			normalized[i] = 1
		default:
			normalized[i] = peak
		}
	}
	return normalized, nil
}
