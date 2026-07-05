package main

// Combine the Map with Flatten for better development experience
func FlatMap[T, U any](i Result[T], transform func(v T) (U, error)) Result[U] {
	return Flatten(Map(i, transform))
}

// Combine the Error with Flatten for better developement experience
func WhenError[T any](r Result[T], handler func(err error) (T, error)) Result[T] {
	return Flatten(Error(r, handler))
}
