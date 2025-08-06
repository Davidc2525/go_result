package result

type Result[T any] struct {
	val T
	err error
}

func Err[T any](e ...error) *Result[T] {
	var r_err error
	if len(e) > 0 {
		r_err = e[0]
	} else {
		r_err = &VoidErr{}
	}
	return &Result[T]{err: r_err}
}
func Ok[T any](some T) *Result[T] {
	return &Result[T]{val: some}
}
func (r *Result[T]) Val() T {
	if r != nil {
		return r.val
	} else {
		var v T
		return v
	}

}
func (r *Result[T]) UnWrap() (T, error) {
	if r != nil {
		return r.val, r.err
	} else {
		var v T
		return v, &VoidErr{}
	}

}
func (r *Result[T]) Err() error {
	if r != nil {
		return r.err
	} else {

		return &VoidErr{}
	}
}
func (r *Result[T]) OK() bool {
	if r == nil {
		return false
	} else {
		return r.err == nil
	}
}
