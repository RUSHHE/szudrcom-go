package config

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var posixTZRe = regexp.MustCompile(`^([A-Za-z]+)([+-]?)(\d{1,2})(?::(\d{2}))?`)

// initLocalTimezone applies OpenWrt's /etc/TZ (e.g. "CST-8") when Go falls back to UTC
// because /usr/share/zoneinfo and /etc/localtime are absent on embedded routers.
func initLocalTimezone() {
	_, offset := time.Now().Zone()
	if offset != 0 {
		return
	}
	raw, err := os.ReadFile("/etc/TZ")
	if err != nil {
		return
	}
	if loc := parsePosixTZ(strings.TrimSpace(string(raw))); loc != nil {
		time.Local = loc
	}
}

func parsePosixTZ(spec string) *time.Location {
	if spec == "" {
		return nil
	}
	if loc, err := time.LoadLocation(spec); err == nil {
		return loc
	}
	m := posixTZRe.FindStringSubmatch(spec)
	if len(m) < 4 {
		return nil
	}
	name := m[1]
	sign := m[2]
	hours, err := strconv.Atoi(m[3])
	if err != nil {
		return nil
	}
	mins := 0
	if m[4] != "" {
		mins, _ = strconv.Atoi(m[4])
	}
	// POSIX TZ offsets are inverted relative to UTC: "CST-8" means UTC+8.
	sec := hours*3600 + mins*60
	if sign == "-" {
		return time.FixedZone(name, sec)
	}
	return time.FixedZone(name, -sec)
}
