package updater

import "testing"

func TestSemVer(t *testing.T) {
	seq := []string{"dev", "1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "v1.0.0", "1.10.0", "10.0.0"}
	for i, a := range seq {
		for j, b := range seq {
			n := CompareVersions(a, b)
			if (n < 0) != (i < j) || (n > 0) != (i > j) {
				t.Fatal(a, b)
			}
		}
	}
	if CompareVersions("1.0.0+a", "v1.0.0+b") != 0 || parse("1.0.0-01") != nil || AssetName("v1.0.0", "windows", "amd64", true) != "myclient-serve_v1.0.0_windows_amd64.exe" {
		t.Fatal("contract")
	}
}
