package view

// Document reads one document value; an edit makes a new value and never changes one already handed out.
type Document interface {
	Property(path, name string) string
	HasNode(path string) bool
}
