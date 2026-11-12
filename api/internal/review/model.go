package review

const (
	RoleClient = "client"
	RoleEditor = "editor"

	StatusInReview         = "in_review"
	StatusChangesRequested = "changes_requested"
	StatusApproved         = "approved"
)

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Stroke struct {
	Tool   string  `json:"tool"`
	Color  string  `json:"color"`
	Points []Point `json:"points"`
}

type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Client    string `json:"client"`
	PosterURL string `json:"posterUrl"`
	CreatedAt string `json:"createdAt"`
}

type ProjectDetail struct {
	Project
	Versions []Version `json:"versions"`
}

type Decision struct {
	By string `json:"by"`
	At string `json:"at"`
}

type Version struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"projectId"`
	Number     int       `json:"number"`
	VideoURL   string    `json:"videoUrl"`
	FPS        int       `json:"fps"`
	UploadedAt string    `json:"uploadedAt"`
	Status     string    `json:"status"`
	Decision   *Decision `json:"decision,omitempty"`
}

type Comment struct {
	ID        string   `json:"id"`
	VersionID string   `json:"versionId"`
	Frame     int      `json:"frame"`
	Author    string   `json:"author"`
	Role      string   `json:"role"`
	Text      string   `json:"text"`
	CreatedAt string   `json:"createdAt"`
	Resolved  bool     `json:"resolved"`
	Strokes   []Stroke `json:"strokes"`
}

type NewComment struct {
	VersionID string
	Frame     int
	Author    string
	Role      string
	Text      string
	Strokes   []Stroke
}
