package model

// AdditionalData represents a key-value pair for additional invoice information.
type AdditionalData struct {
    key   string
    value string
}

func NewAdditionalData(key, value string) *AdditionalData {
    return &AdditionalData{
        key:   key,
        value: value,
    }
}

func (a *AdditionalData) GetKey() string {
    return a.key
}

func (a *AdditionalData) GetValue() string {
    return a.value
}
