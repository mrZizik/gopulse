package models

type Result struct {
	address string
	status  Status
	// notUpEllapsed time.Duration
}

func NewResult(address string) *Result {
	return &Result{address: address, status: Unknown}
}

func (r *Result) setStatus(status Status) {
	// var ellapsed time.Duration = 0
	//
	// if (r.status == Status.Up && status != Statup.Up) {
	//
	// }

	r.status = status
}

type Status int

const (
	Unknown Status = iota
	Up
	Down
	Degraded
)
