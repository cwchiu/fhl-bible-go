package mcp

import (
	"encoding/json"
	"testing"
)

// FuzzStrongRefUnmarshal: arbitrary JSON bytes must not panic.
func FuzzStrongRefUnmarshal(f *testing.F) {
	for _, s := range []string{`"G26"`, `"H26"`, `26`, `-1`, `0`, `null`, `true`, `{}`, `[]`, `1.5`, `" 26 "`, `9999999999999999999999`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var r strongRef
		_ = json.Unmarshal(data, &r)
		var a dictArgs
		_ = json.Unmarshal(data, &a)
	})
}

// FuzzBookRefUnmarshal: arbitrary JSON bytes must not panic.
func FuzzBookRefUnmarshal(f *testing.F) {
	for _, s := range []string{`"8"`, `"得"`, `"Ruth"`, `8`, `-1`, `null`, `{}`, `1.5`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var r bookRef
		_ = json.Unmarshal(data, &r)
		var a placesArgs
		_ = json.Unmarshal(data, &a)
	})
}

// FuzzToolArgsUnmarshal feeds arbitrary bytes into every tool argument
// struct; decoding must error or succeed, never panic.
func FuzzToolArgsUnmarshal(f *testing.F) {
	f.Add([]byte(`{"query":"神","limit":100}`))
	f.Add([]byte(`{"book":40,"chapter":4,"verse":"1-11"}`))
	f.Add([]byte(`{"sn":"G26"}`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[]`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var v verseArgs
		_ = json.Unmarshal(data, &v)
		var c commentaryArgs
		_ = json.Unmarshal(data, &c)
		var w wordsArgs
		_ = json.Unmarshal(data, &w)
		var s searchArgs
		_ = json.Unmarshal(data, &s)
		var d dictArgs
		_ = json.Unmarshal(data, &d)
		var cs commentarySearchArgs
		_ = json.Unmarshal(data, &cs)
		var tp topicArgs
		_ = json.Unmarshal(data, &tp)
		var ap apocryphaArgs
		_ = json.Unmarshal(data, &ap)
		var af apostolicFathersArgs
		_ = json.Unmarshal(data, &af)
		var pl placesArgs
		_ = json.Unmarshal(data, &pl)
		var me measureArgs
		_ = json.Unmarshal(data, &me)
		var ca calendarArgs
		_ = json.Unmarshal(data, &ca)
		var ve versionsArgs
		_ = json.Unmarshal(data, &ve)
	})
}
