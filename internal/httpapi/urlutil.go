package httpapi

import "net/url"

func neturlParse(raw string) (*url.URL, error) {
	return url.Parse(raw)
}
