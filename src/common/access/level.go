package access

// Level is how far a grant opens a scope; write includes read.
type Level string

const (
	LevelRead  Level = "read"
	LevelWrite Level = "write"
)

func (l Level) String() string {
	return string(l)
}

func (l Level) IsValid() bool {
	return l == LevelRead || l == LevelWrite
}

func (l Level) Includes(required Level) bool {
	return l == LevelWrite || (l == LevelRead && required == LevelRead)
}
