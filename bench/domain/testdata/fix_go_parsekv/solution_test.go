package solution

import (
	"reflect"
	"testing"
)

func TestParseKV(t *testing.T) {
	cases := []struct {
		in   string
		want map[string]string
	}{
		{"a=1,b=2", map[string]string{"a": "1", "b": "2"}},
		{" host = nas.lan , port= 8080 ", map[string]string{"host": "nas.lan", "port": "8080"}},
		{"token=abc==,x=", map[string]string{"token": "abc==", "x": ""}},
		{"a=1,,b=2,", map[string]string{"a": "1", "b": "2"}},
		{"", map[string]string{}},
		{"a=1,a=2", map[string]string{"a": "2"}},
	}
	for _, c := range cases {
		got, err := ParseKV(c.in)
		if err != nil {
			t.Errorf("ParseKV(%q) error %v", c.in, err)
			continue
		}
		if got == nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseKV(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}

func TestParseKVErrors(t *testing.T) {
	for _, in := range []string{"novalue", "a=1,broken", "=5", " = 5"} {
		if _, err := ParseKV(in); err == nil {
			t.Errorf("ParseKV(%q) should return an error", in)
		}
	}
}
