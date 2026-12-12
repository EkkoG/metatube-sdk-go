package number

import (
	"path"
	"regexp"
	"strings"
)

// restoreTags are suffixes appended by AI mosaic-restoration tools, which
// are not a part of the movie number. For instance, Jasna appends "-LTX"
// when the LTX restoration model is used (e.g. "ABP-030-LTX"), and such
// numbers must be trimmed to "ABP-030" before searching, otherwise they
// cannot be matched by any provider.
const restoreTags = `ltx|basicvsr(?:\+\+)?|restored?|jasna|ja\d?|rgtmc|prob\d*`

var (
	partSuffixRe        = regexp.MustCompile(`(?i)^([a-z\d]*[a-z]{2,}[-_]\d{2,})[-_]\d{1,2}$`)
	dateSuffixRe        = regexp.MustCompile(`[-_]\d{4}[-_]\d{2}[-_]\d{2}$`)
	codeLikeRe          = regexp.MustCompile(`(?i)^(?:\d{0,4}[a-z]{1,8}[-_]?[a-z]?\d{2,6}|[a-z]{1,8}[-_][a-z]?\d{2,6})$`)
	fc2NumRe            = regexp.MustCompile(`(?i)^FC2[-_]?(?:PPV[-_]?)?(\d{5,7})$`)
	dateCodeRe          = regexp.MustCompile(`^(\d{4,6})[-_](\d{2,3})$`)
	alnumCodeSplitRe    = regexp.MustCompile(`^(\d*)([A-Z]{2,})([A-Z]?\d+)$`)
	prefixedZeroPadRe   = regexp.MustCompile(`(?i)^(\d{2,3})([a-z]{2,7})[-_](\d{2,5})$`)
	standardZeroPadRe   = regexp.MustCompile(`(?i)^([a-z]{2,7})[-_]0+(\d{3,})$`)
	heyzoUnderscoreRe   = regexp.MustCompile(`(?i)^(heyzo)_(\d{3,5})$`)
	nonAlnumRe          = regexp.MustCompile(`[^A-Z0-9]`)
)

func Trim(s string) string {
	const maxExtLength = 7
	if ext := path.Ext(s); len(ext) < maxExtLength {
		s = s[:len(s)-len(ext)] // trim extension
	}
	s = regexp.MustCompile(`(?i)([a-z\d]+\.(?:com|net|top|xyz|tv|la|me))(?:[^a-z\d]|$)`).
		ReplaceAllString(s, "") // trim domain
	dashMatch := ""
	for _, m := range regexp.MustCompile(`(?i)[a-z\d]+(?:[-_][a-z\d]{2,})+`).FindAllString(s, -1) {
		if strings.ContainsAny(m, "0123456789") {
			dashMatch = m
			break
		}
	}
	if dashMatch != "" {
		s = dashMatch // first find number with dashes
	} else if ss := regexp.MustCompile(`(?i)((?:[a-z]+\d|\d+[a-z])[a-z\d]+)`).FindStringSubmatch(s); len(ss) > 1 {
		s = ss[1] // otherwise find number with alphas & digits
	}
	s = regexp.MustCompile(`(?i)^(?:f?hd|sd)[-_](.*$)`).
		ReplaceAllString(s, "${1}") // trim special prefixes
	s = regexp.MustCompile(`(?i)[-_.](dvd|iso|mkv|mp4|c?avi|\d*fps|whole|(f|hhb)?hd\d*|sd\d*|(?:360|480|720|1080|2160)[pi]|X1080X|uncensored|leak|[2468]k(?:s|24|30|60|120)?|[xh]26[45])+`).
		ReplaceAllString(s, "") // trim tags
	s = regexp.MustCompile(`(?i)(^|[-_\s]+)(carib(b?ean)?(com)?(pr)?|1?Pond?o?|10mu(sume)?|paco(paco)?(mama)?|mura(mura)?|Tokyo[-_\s]?Hot)([-_\s]+(?P<pattern>\d{4,}[-_]\d{2,}|[a-z]{1,4}\d{2,4})|$)`).
		ReplaceAllString(s, "${pattern}") // trim makers
	s = regexp.MustCompile(`^(?i)\s*(FC2[-_]?PPV)[-_]`).
		ReplaceAllString(s, "FC2-") // normalize fc2 prefixes
	for re := regexp.MustCompile(`(?i)([-_](c|uc|ch|bd|cd\d{1,2}|(?:wm|mp4|` + restoreTags + `)+)|hhb\d*|ch|A|B|C|D)\s*$`); re.MatchString(s); {
		s = re.ReplaceAllString(s, "") // repeatedly trim suffixes
	}
	if !IsUncensored(s) {
		if m := partSuffixRe.FindStringSubmatch(s); len(m) == 2 {
			s = m[1]
		}
	}
	return strings.TrimSpace(s)
}

// LooksLikeCode reports whether s looks like a structured movie number rather than a free-text title.
func LooksLikeCode(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if IsFC2(s) || IsUncensored(s) || IsSpecial(s) {
		return true
	}
	return codeLikeRe.MatchString(s)
}

func stripLeadingZeros(digits string) string {
	trimmed := strings.TrimLeft(digits, "0")
	if trimmed == "" {
		return "0"
	}
	return trimmed
}

func splitAlnumCode(raw string) (prefix, letters, numPrefix, digits string, ok bool) {
	cleaned := dateSuffixRe.ReplaceAllString(strings.TrimSpace(raw), "")
	alnum := nonAlnumRe.ReplaceAllString(strings.ToUpper(cleaned), "")
	m := alnumCodeSplitRe.FindStringSubmatch(alnum)
	if len(m) != 4 {
		return "", "", "", "", false
	}
	tail := m[3]
	if len(tail) > 1 && tail[0] >= 'A' && tail[0] <= 'Z' {
		numPrefix = tail[:1]
		digits = stripLeadingZeros(tail[1:])
	} else {
		digits = stripLeadingZeros(tail)
	}
	return m[1], m[2], numPrefix, digits, true
}

// Match reports whether candidate refers to the same movie number as keyword.
// It tolerates zero-padding differences (e.g. 259LUXU-0427 vs LUXU-427, BNDV-00427 vs BNDV-427),
// separator differences (e.g. 050115-193 vs 050115_193), FC2 prefix variations, and an optional
// numeric studio prefix on one side, while rejecting unrelated codes (e.g. KV-100 vs KKV-1000,
// 259LUXU-1908 vs 259LUXU-1927, SSIS-082 vs VDD-187).
func Match(keyword, candidate string) bool {
	kw := strings.TrimSpace(keyword)
	cand := strings.TrimSpace(candidate)
	if kw == "" || cand == "" {
		return false
	}
	candNoDate := dateSuffixRe.ReplaceAllString(cand, "")
	if strings.EqualFold(kw, cand) || strings.EqualFold(kw, candNoDate) {
		return true
	}

	// FC2 comparison.
	if km := fc2NumRe.FindStringSubmatch(kw); len(km) == 2 {
		if cm := fc2NumRe.FindStringSubmatch(candNoDate); len(cm) == 2 {
			return km[1] == cm[1]
		}
		// Some providers store bare digits for FC2 IDs.
		return strings.EqualFold(candNoDate, km[1])
	}

	// Uncensored date-style comparison (e.g. 050115-193 vs 050115_193).
	if km := dateCodeRe.FindStringSubmatch(kw); len(km) == 3 {
		if cm := dateCodeRe.FindStringSubmatch(candNoDate); len(cm) == 3 {
			return km[1] == cm[1] && stripLeadingZeros(km[2]) == stripLeadingZeros(cm[2])
		}
		return false
	}

	kwAlnum := nonAlnumRe.ReplaceAllString(strings.ToUpper(kw), "")
	candAlnum := nonAlnumRe.ReplaceAllString(strings.ToUpper(candNoDate), "")
	if kwAlnum != "" && kwAlnum == candAlnum {
		return true
	}

	kp, kl, knp, kd, kok := splitAlnumCode(kw)
	cp, cl, cnp, cd, cok := splitAlnumCode(candNoDate)
	if !kok || !cok {
		return false
	}
	if kl != cl || knp != cnp || kd != cd {
		return false
	}
	// If both carry a numeric studio prefix, they must match; if only one does (e.g. 229SCUTE-1093 vs SCUTE-1093), allow it.
	if kp != "" && cp != "" && stripLeadingZeros(kp) != stripLeadingZeros(cp) {
		return false
	}
	return true
}

// FallbackKeywords generates alternate normalized forms for a trimmed movie number
// when searching the primary keyword yields no verified match.
func FallbackKeywords(keyword string) []string {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return nil
	}
	var out []string
	seen := map[string]struct{}{strings.ToUpper(kw): {}}
	add := func(q string) {
		if q == "" {
			return
		}
		u := strings.ToUpper(q)
		if _, exists := seen[u]; !exists {
			seen[u] = struct{}{}
			out = append(out, q)
		}
	}

	// FC2-555173 -> FC2-PPV-555173
	if m := fc2NumRe.FindStringSubmatch(kw); len(m) == 2 {
		add("FC2-PPV-" + m[1])
		add("FC2-" + m[1])
		return out
	}

	// HEYZO_1816 -> HEYZO-1816
	if m := heyzoUnderscoreRe.FindStringSubmatch(kw); len(m) == 3 {
		add(strings.ToUpper(m[1]) + "-" + m[2])
		return out
	}

	// 050115-193 <-> 050115_193
	if m := dateCodeRe.FindStringSubmatch(kw); len(m) == 3 {
		add(m[1] + "-" + m[2])
		add(m[1] + "_" + m[2])
		return out
	}

	// 259LUXU-0427 -> 259LUXU-427, LUXU-0427, LUXU-427; 229SCUTE-1093 -> SCUTE-1093
	if m := prefixedZeroPadRe.FindStringSubmatch(kw); len(m) == 4 {
		pref, letters, digits := m[1], strings.ToUpper(m[2]), m[3]
		stripped := stripLeadingZeros(digits)
		if stripped != digits {
			add(pref + letters + "-" + stripped)
		}
		add(letters + "-" + digits)
		if stripped != digits {
			add(letters + "-" + stripped)
		}
		return out
	}

	// BNDV-00427 -> BNDV-427
	if m := standardZeroPadRe.FindStringSubmatch(kw); len(m) == 3 {
		add(strings.ToUpper(m[1]) + "-" + m[2])
	}

	return out
}

// IsUncensored returns true if the number is belonged to uncensored movie.
// It should be noted that this function is not accurate and can only be
// used to detect number of some certain movie studio.
func IsUncensored(s string) bool {
	return regexp.
		MustCompile(`^(?i)(\d{4,6}[-_]\d{2,3}|(cz|gedo|k|n|kb|se)\d{2,4}|(heyzo|xxx-av|heydouga|kin8)[-_].+)|([hc]0930|h4610|av9898|1000giri)[-_][a-z\d]+$`).
		MatchString(s)
}

// IsFC2 returns true if the number is fc2 video type.
func IsFC2(s string) bool {
	return regexp.
		MustCompile(`^(?i)FC2([-_]?PPV)?[-_]?\d+$`).
		MatchString(s)
}

// IsSpecial returns true if the number is special compare to other regular numbers.
func IsSpecial(s string) bool {
	if IsUncensored(s) || IsFC2(s) {
		return true
	}
	return regexp.
		MustCompile(`^(?i)(gcolle|getchu|gyutto|pcolle|mywife)[-_]?.+$`).
		MatchString(s)
}

// RequiresFaceDetection returns true if the movie cover
// requires face detection.
func RequiresFaceDetection(s string) bool {
	if IsSpecial(s) {
		return true
	}
	if regexp.MustCompile(`(?i)^\d+[a-z]+`).MatchString(s) {
		return true
	}
	if shiroutoRe.MatchString(s) {
		return true
	}
	return false
}
