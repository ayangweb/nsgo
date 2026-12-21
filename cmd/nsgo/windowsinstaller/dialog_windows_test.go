package windowsinstaller

import "testing"

func TestBrowseInstallDirectoryUsesAppSubfolder(t *testing.T) {
	for _, tc := range []struct{ selected, name, want string }{
		{`D:\Software`, "EcoPaste", `D:\Software\EcoPaste`},
		{`D:\Software\`, "EcoPaste", `D:\Software\EcoPaste`},
		{`D:\Software\EcoPaste`, "EcoPaste", `D:\Software\EcoPaste`},
		{`d:\software\ecopaste`, "EcoPaste", `d:\software\ecopaste`},
		{`D:\Software\EcoPaste\`, "EcoPaste", `D:\Software\EcoPaste`},
		{`D:\Software\EcoPaste2`, "EcoPaste", `D:\Software\EcoPaste2\EcoPaste`},
		{`D:\`, "EcoPaste", `D:\EcoPaste`},
	} {
		if got := browseInstallDirectory(tc.selected, tc.name); got != tc.want {
			t.Errorf("browseInstallDirectory(%q, %q) = %q, want %q", tc.selected, tc.name, got, tc.want)
		}
	}
}
