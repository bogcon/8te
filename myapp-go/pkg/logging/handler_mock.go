package logging

import (
	"context"
	"log/slog"
	"sync"
)

// MockKeyNotFound is the type of value returned by [LogHandlerMock.ValueAt]
// in case the searched key is not found.
type MockKeyNotFound struct{}

// MockAny can be passed to [MockHandler.ValueAt] as a call index,
// in case the order is not known/important/multiple logs happen concurrently.
const MockAny uint = 0

// MockHandler is a mock for [slog.Handler],
// which allows us to intercept the log calls and assert on the log content.
type MockHandler struct {
	loggedKeyValues [][]slog.Attr
	logCallsCnt     map[slog.Level]uint32
	attrs           []slog.Attr
	mu              *sync.RWMutex
}

// NewMockHandler instantiates a new MockHandler object.
func NewMockHandler() *MockHandler {
	return &MockHandler{
		mu:          new(sync.RWMutex),
		logCallsCnt: make(map[slog.Level]uint32, 4),
	}
}

// Handle mock logic.
func (mock *MockHandler) Handle(_ context.Context, record slog.Record) error {
	mock.mu.Lock()
	defer mock.mu.Unlock()

	lvl := record.Level
	mock.logCallsCnt[lvl]++

	// the default behaviour is to store values in a slice.
	// values can be retrieved later with ValueAt.
	attrs := make([]slog.Attr, 0, len(mock.attrs)+record.NumAttrs()+1)
	attrs = append(attrs, slog.Attr{Key: "msg", Value: slog.StringValue(record.Message)})
	attrs = append(attrs, mock.attrs...)
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, attr)

		return true
	})
	mock.loggedKeyValues = append(mock.loggedKeyValues, attrs)

	return nil
}

// Enabled mock logic, which always returns true.
func (mock *MockHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

// WithAttrs mock logic, which stores the passed attributes in the MockHandler struct,
// so that they can be retrieved later with ValueAt.
func (mock *MockHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	mock.mu.Lock()
	defer mock.mu.Unlock()

	mock.attrs = append(mock.attrs, attrs...)

	return mock
}

// WithGroup mock logic, which does nothing and returns the same MockHandler instance.
func (mock *MockHandler) WithGroup(_ string) slog.Handler {
	return mock
}

// ValueAt returns the value for a key at given call, in case no callback was set.
// Calls are positive numbers (starting with 1).
// If the order of the calls is not known/important/multiple logs happen concurrently,
// you can use [MockAny].
// If the key is not found,  [MockKeyNotFound] is returned.
func (mock *MockHandler) ValueAt(callNo uint, forKey string) any {
	mock.mu.RLock()
	defer mock.mu.RUnlock()

	if callNo == MockAny {
		for call := range len(mock.loggedKeyValues) {
			value := mock.valueAt(call+1, forKey)
			if _, isNotFound := value.(MockKeyNotFound); !isNotFound {
				return value
			}
		}

		return MockKeyNotFound{}
	}

	return mock.valueAt(int(callNo), forKey)
}

func (mock *MockHandler) valueAt(callNo int, forKey any) any {
	if len(mock.loggedKeyValues) >= callNo {
		for _, attr := range mock.loggedKeyValues[callNo-1] {
			if attr.Key == forKey {
				return attr.Value.Any()
			}
		}
	}

	return MockKeyNotFound{}
}

// LogCallsCount returns the no. of times Error/Warn/Info/Debug was called.
// Differentiate methods calls count by passing the appropriate level.
func (mock *MockHandler) LogCallsCount(lvl slog.Level) int {
	mock.mu.RLock()
	defer mock.mu.RUnlock()

	return int(mock.logCallsCnt[lvl])
}
