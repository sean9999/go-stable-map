package stablemap

type Maybe[T any] struct {
	Val    T
	Exists bool
}

func (m Maybe[T]) Set(v T) {
	m.Val = v
	m.Exists = true
}

func Definitely[T any](v T) Maybe[T] {
	return Maybe[T]{Val: v, Exists: true}
}
