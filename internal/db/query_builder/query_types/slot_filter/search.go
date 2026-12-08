package slot_filter

import "strings"

type SearchFilter struct {
	*baseSlotFilter
}

const searchSQL = "ORDER BY s.id DESC OFFSET $2 LIMIT $3;"

func (f SearchFilter) GetQueryBase() string {
	return slotSQL + " " + searchSQL
}

// likePattern matches text anywhere, case aside, with LIKE's own wildcards in text taken literally
func likePattern(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
	return "%" + escaped + "%"
}

// NewSearchFilter finds the levels whose name or description contains query
func NewSearchFilter(query string) SearchFilter {
	filter := SearchFilter{}
	filter.baseSlotFilter = newBaseSlotFilter(filter.GetQueryBase,
		[]string{"s.name ILIKE $4 OR s.description ILIKE $4"}, likePattern(query))
	return filter
}
