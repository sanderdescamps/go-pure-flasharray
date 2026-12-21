package flashclient

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// ClearableInt64 encodes negative values as the empty string used by the API to
// clear a numeric setting. An empty string decodes to -1.
type ClearableInt64 int64

func (v ClearableInt64) MarshalJSON() ([]byte, error) {
	if v < 0 {
		return []byte(`""`), nil
	}
	return json.Marshal(int64(v))
}

func (v *ClearableInt64) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte(`""`)) {
		*v = -1
		return nil
	}
	if bytes.Equal(data, []byte("null")) {
		return fmt.Errorf("cannot decode null as ClearableInt64")
	}
	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*v = ClearableInt64(value)
	return nil
}
