package slot

import "strings"

// MaxLabels is the most author labels a level keeps
const MaxLabels = 10

// ParseLabels reads a published level's authorLabels, LABEL_Long,LABEL_Musical,…: the labels its
// creator picked. Anything that isn't a LABEL_ name is dropped, and so are repeats.
func ParseLabels(s string) []string {
	labels := []string{}
	for _, label := range strings.Split(s, ",") {
		label = strings.TrimSpace(label)
		if len(label) <= len("LABEL_") || len(label) > 64 || !strings.HasPrefix(label, "LABEL_") ||
			strings.ContainsAny(label, " <>&\"'") {
			continue
		}
		if !contains(labels, label) && len(labels) < MaxLabels {
			labels = append(labels, label)
		}
	}
	return labels
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
