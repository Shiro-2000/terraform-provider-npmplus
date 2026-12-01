package client

import "testing"

func TestTrim(t *testing.T) {
	allowed := map[string]schemaProp{"domain_names": {}, "ssl_forced": {}}

	p := map[string]any{"domain_names": []string{"a"}, "npmplus_directory": "", "npmplus_mtls_certificate_id": int64(0), "x": []int64{}}
	if err := trim(p, allowed, "dead-hosts"); err != nil {
		t.Fatal(err)
	}
	if _, ok := p["npmplus_directory"]; ok || len(p) != 1 {
		t.Fatalf("default-valued unsupported fields must be dropped: %v", p)
	}

	p = map[string]any{"domain_names": []string{"a"}, "npmplus_directory": "prod"}
	if err := trim(p, allowed, "dead-hosts"); err == nil {
		t.Fatal("expected an error for a non-default unsupported field")
	}
}
