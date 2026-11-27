package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func CompactBlockFields(m dsl.Matcher) {
	m.Match(
		`type Block struct { $*_; $field int; $*_ }`,
		`type Block struct { $*_; $field [$n]int; $*_ }`,
		`type Block struct { $*_; $field []int; $*_ }`,
	).At(m["field"]).Report("Use a fixed-width integer for stored block data")
}
