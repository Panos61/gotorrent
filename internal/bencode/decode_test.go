package bencode

import "testing"

func TestDecodeInteger(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		want    int64
		wantN   int
		wantErr bool
	}{
		{"positive", []byte("i42e"), 42, 4, false},
		{"negative", []byte("i-7e"), -7, 4, false},
		{"zero", []byte("i0e"), 0, 3, false},
		{"leading zero", []byte("i042e"), 0, 0, true},
		{"negative zero", []byte("i-0e"), 0, 0, true},
		{"empty", []byte("ie"), 0, 0, true},
		{"no terminator", []byte("i42"), 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, n, err := Decode(tt.input, 0)
			if tt.wantErr {
				if err == nil {
					t.Errorf("wanted error, got nil")
				}
				if n != 0 {
					t.Errorf("on error want 0 bytes consumed, got %d", n)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if val != tt.want {
				t.Errorf("want %d, got %v", tt.want, val)
			}
			if n != tt.wantN {
				t.Errorf("want %d bytes consumed, got %d", tt.wantN, n)
			}
		})
	}
}

func TestDecodeString(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		want    string
		wantN   int
		wantErr bool
	}{
		{"simple", []byte("5:hello"), "hello", 7, false},
		{"empty", []byte("0:"), "", 2, false},
		{"truncated", []byte("5:hel"), "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, n, err := Decode(tt.input, 0)
			if tt.wantErr {
				if err == nil {
					t.Errorf("wanted error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if val != tt.want {
				t.Errorf("want %q, got %v", tt.want, val)
			}
			if n != tt.wantN {
				t.Errorf("want %d bytes consumed, got %d", tt.wantN, n)
			}
		})
	}
}

func TestDecodeDict(t *testing.T) {
	input := []byte("d8:announce26:http://tracker.example.com4:infod4:name8:test.isoee")

	val, _, err := Decode(input, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	dict, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("want map, got %T", val)
	}

	announce, ok := dict["announce"].(string)
	if !ok {
		t.Fatalf("announce is not a string")
	}
	if announce != "http://tracker.example.com" {
		t.Errorf("want tracker URL, got %q", announce)
	}

	info, ok := dict["info"].(map[string]any)
	if !ok {
		t.Fatalf("info is not a map")
	}

	name, ok := info["name"].(string)
	if !ok {
		t.Fatalf("name is not a string")
	}
	if name != "test.iso" {
		t.Errorf("want test.iso, got %q", name)
	}
}

// malformedInputs come from files and trackers we don't control. Each one must
// be reported as an error, never as a panic.
var malformedInputs = []struct {
	name  string
	input string
}{
	{"empty input", ""},
	{"dictionary ends after key", "d3:foo"},
	{"length without colon in list", "l1:a5"},
	{"huge string length", "9223372036854775807:a"},
	{"string longer than data", "d4:info9:abce"},
	{"unterminated list", "l1:a"},
	{"unterminated dictionary", "d3:foo3:bar"},
}

func TestDecodeMalformed(t *testing.T) {
	for _, tt := range malformedInputs {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panicked: %v", r)
				}
			}()

			if val, _, err := Decode([]byte(tt.input), 0); err == nil {
				t.Errorf("wanted error, got value %v", val)
			}
		})
	}
}

func TestExtractRawValueMalformed(t *testing.T) {
	for _, tt := range malformedInputs {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("panicked: %v", r)
				}
			}()

			if _, _, err := ExtractRawValue(0, "info", []byte(tt.input)); err == nil {
				t.Errorf("wanted error, got nil")
			}
		})
	}
}
