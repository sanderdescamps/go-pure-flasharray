package flashclient

// FixedReference represents a reference to an object with a fixed ID and name.
type FixedReference struct {
	Name string `json:"name,omitempty"`
	Id   string `json:"id,omitempty"`
}

func (f FixedReference) GetId() string { return f.Id }

func (f FixedReference) GetName() string { return f.Name }

// NoIdReference represents a reference to an object with a name but no fixed ID.
type NoIdReference struct {
	Name string `json:"name,omitempty"`
}

func (f NoIdReference) GetName() string { return f.Name }

// DestroyableReference represents a reference to an object that can be destroyed before it is actually eradicated.
type DestroyableReference struct {
	// Destroyed indicates if resource has been destroyed and is pending eradication
	Destroyed bool `json:"destroyed"`
	// TimeRemaining is the time in milliseconds until the destroyed resource is permanently eradicated
	TimeRemaining int64 `json:"time_remaining,omitempty"`
}

func (f DestroyableReference) GetDestroyed() bool { return f.Destroyed }
