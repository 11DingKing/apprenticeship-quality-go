package config

import (
	"testing"
)

func TestValidateConfig(t *testing.T) {
	if e := Validate(Config{Addr: ":8080", DBPath: "x", SessionTTL: "1h"}); e != nil {
		t.Fatal(e)
	}
	for _, c := range []Config{{DBPath: "x", SessionTTL: "1h"}, {Addr: ":8080", SessionTTL: "1h"}, {Addr: "bad", DBPath: "x", SessionTTL: "1h"}} {
		if Validate(c) == nil {
			t.Fatal("invalid accepted")
		}
	}
}
