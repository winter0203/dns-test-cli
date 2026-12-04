package main

import "testing"

func TestLocalOneDNSProfilesAreMergedOnce(t *testing.T) {
	l := &list{Resolvers: []resolver{{ID: "cloudflare"}}}
	addLocalResolvers(l)
	addLocalResolvers(l)

	for _, id := range []string{"onedns-pure", "onedns-block", "onedns-family"} {
		count := 0
		for _, r := range l.Resolvers {
			if r.ID == id {
				count++
			}
		}
		if count != 1 {
			t.Errorf("resolver %q count = %d, want 1", id, count)
		}
	}

	for _, r := range l.Resolvers {
		if r.ID == "onedns-pure" && (r.DoT == nil || r.DoH == nil || len(r.UDP) == 0 || len(r.UDP6) == 0) {
			t.Errorf("OneDNS Pure is missing protocol endpoints: %+v", r)
		}
		if r.ID == "onedns-block" && (r.DoT == nil || r.DoH == nil || len(r.UDP) == 0 || len(r.UDP6) == 0) {
			t.Errorf("OneDNS Block is missing protocol endpoints: %+v", r)
		}
		if r.ID == "onedns-family" && len(r.UDP) == 0 {
			t.Errorf("OneDNS Family is missing UDP endpoints: %+v", r)
		}
	}
}
