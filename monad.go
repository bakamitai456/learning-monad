package main

func Optional[T any](v T) Result[T] {
	return Success(v)
}

// Implementation of Endofunctor which transform the input
func Map[T, U any](r Result[T], transform func(T) (U, error)) Result[Result[U]] {
	if r.Err != nil {
		return Fail[Result[U]](r.Err)
	}

	result, err := transform(r.Value)
	if err != nil {
		return Fail[Result[U]](err)
	}

	return Success(Result[U]{
		Value: result,
	})
}

// Implementation of Endofunctor which handle the error
func Error[T any](r Result[T], handler func(err error) (T, error)) Result[Result[T]] {
	if r.Err == nil {
		return Success(r)
	}

	result, err := handler(r.Err)
	if err != nil {
		return Fail[Result[T]](err)
	}

	return Success(Result[T]{
		Value: result,
	})
}

// Implementation of Eta to put the value into the result
func Success[T any](v T) Result[T] {
	return Result[T]{
		Value: v,
	}
}

// Implementation of Eta to put the error into the result gracefully
func Fail[T any](err error) Result[T] {
	return Result[T]{
		Err: err,
	}
}

// Implementation of monadic context
type Result[U any] struct {
	Value U
	Err   error
}

// Implementation of 
func Flatten[T any](r Result[Result[T]]) Result[T] {
	if r.Err != nil {
		return Fail[T](r.Err)
	}

	return r.Value
}
