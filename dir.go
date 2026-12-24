package tarpit

import (
	"fmt"
	"html"
	"path"
	"strings"
	"time"
)

var dirTrapSegments = map[string]struct{}{
	"code":       {},
	"backups":    {},
	"backup":     {},
	"admin":      {},
	"panel":      {},
	"wp-admin":   {},
	"phpmyadmin": {},
	"cpanel":     {},
	"config":     {},
	"private":    {},
	"secret":     {},
	"secrets":    {},
	"db_dumps":   {},
	".git":       {},
	".svn":       {},
}

func isDirTrapRequest(urlPath string) bool {
	clean := path.Clean("/" + strings.ToLower(urlPath))
	for _, seg := range strings.Split(strings.Trim(clean, "/"), "/") {
		if _, ok := dirTrapSegments[seg]; ok {
			return true
		}
	}
	return false
}

func generateDummyDirListing(urlPath string) string {
	cleanPath := path.Clean("/" + urlPath)
	escapedPath := html.EscapeString(cleanPath)
	trimmed := strings.Trim(cleanPath, "/")
	isRoot := trimmed == "" || !strings.Contains(trimmed, "/")
	modTime := time.Now().Add(-48 * time.Hour).Format("2006-01-02")

	hasTrailingSlash := strings.HasSuffix(urlPath, "/") || cleanPath == "/"
	hrefPrefix := ""
	parentHref := "../"
	if !hasTrailingSlash {
		hrefPrefix = html.EscapeString(path.Base(cleanPath)) + "/"
		parentHref = "./"
	}

	var entries string
	if isRoot {
		entries = fmt.Sprintf(`   <tr><td><a href="%sbackups/">backups/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="%sconfig/">config/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="%sdb_dumps/">db_dumps/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="%ssecrets/">secrets/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>`,
			hrefPrefix, modTime,
			hrefPrefix, modTime,
			hrefPrefix, modTime,
			hrefPrefix, modTime,
		)
	} else {
		f1 := randomName(4, 12)
		f2 := randomName(4, 12)
		entries = fmt.Sprintf(
			`   <tr><td><a href="%s%s/">%s/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>
   <tr><td><a href="%s%s/">%s/</a></td><td align="right">%s  </td><td align="right">  - </td><td>&nbsp;</td></tr>`,
			hrefPrefix, f1, f1, modTime,
			hrefPrefix, f2, f2, modTime,
		)
	}

	return fmt.Sprintf(`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 3.2 Final//EN">
<html>
 <head>
  <title>Index of %s</title>
 </head>
 <body>
<h1>Index of %s</h1>
  <table>
   <tr><th>Name</th><th>Last modified</th><th>Size</th><th>Description</th></tr>
   <tr><th colspan="4"><hr></th></tr>
   <tr><td><a href="%s">Parent Directory</a></td><td>&nbsp;</td><td align="right">  - </td><td>&nbsp;</td></tr>
%s
   <tr><th colspan="4"><hr></th></tr>
  </table>
</body></html>
`, escapedPath, escapedPath, parentHref, entries)
}
