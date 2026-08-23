package imports

import (
	"fmt"
	"strings"
)

type Result struct {
	Accepted, Rejected int
	Errors             []string
}

func (r Result) Summary() string {
	return fmt.Sprintf("accepted=%d rejected=%d errors=%s", r.Accepted, r.Rejected, strings.Join(r.Errors, "; "))
}
func (r *Result) Accept() { r.Accepted++ }
func (r *Result) Reject(err error) {
	r.Rejected++
	if err != nil {
		r.Errors = append(r.Errors, err.Error())
	}
}
