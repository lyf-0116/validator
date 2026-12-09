package validator

import (
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type selectorLeaf struct {
	Name  string `validate:"required"`
	Other string `validate:"required"`
}

type selectorOrder struct {
	Item      *selectorLeaf `validate:"required"`
	ItemExtra selectorLeaf
	Items     []selectorLeaf          `validate:"dive"`
	Lookup    map[string]selectorLeaf `validate:"dive"`
}

type selectorRandomForm struct {
	Rows      []selectorLeaf `validate:"dive"`
	RowsExtra []selectorLeaf `validate:"dive"`
}

type selectorNested struct {
	Streams      [][]selectorLeaf `validate:"dive,dive"`
	StreamsExtra [][]selectorLeaf `validate:"dive,dive"`
}

func selectorErrorPaths(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}

	paths := make([]string, 0, len(errs))
	for _, fe := range errs {
		paths = append(paths, fe.StructNamespace())
	}
	sort.Strings(paths)
	return paths
}

func selectorAssertPaths(t *testing.T, err error, want ...string) {
	t.Helper()
	sort.Strings(want)
	got := selectorErrorPaths(t, err)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got paths %v, want %v", got, want)
	}
}

func selectorRows(prefix string, n int) []string {
	paths := make([]string, 0, n*2)
	for i := 0; i < n; i++ {
		paths = append(paths,
			fmt.Sprintf("%s.Rows[%d].Name", prefix, i),
			fmt.Sprintf("%s.Rows[%d].Other", prefix, i))
	}
	return paths
}

func selectorExtraRows(prefix string, n int) []string {
	paths := make([]string, 0, n*2)
	for i := 0; i < n; i++ {
		paths = append(paths,
			fmt.Sprintf("%s.RowsExtra[%d].Name", prefix, i),
			fmt.Sprintf("%s.RowsExtra[%d].Other", prefix, i))
	}
	return paths
}

func TestPartialSelectorParentSubtrees(t *testing.T) {
	v := New()
	input := selectorOrder{
		Item:      &selectorLeaf{},
		ItemExtra: selectorLeaf{},
		Items:     []selectorLeaf{{}, {}, {}},
		Lookup:    map[string]selectorLeaf{"a": {}, "b": {}},
	}

	t.Run("struct parent", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Item"),
			"selectorOrder.Item.Name",
			"selectorOrder.Item.Other",
		)
	})

	t.Run("slice parent covers every element", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Items"),
			"selectorOrder.Items[0].Name",
			"selectorOrder.Items[0].Other",
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[1].Other",
			"selectorOrder.Items[2].Name",
			"selectorOrder.Items[2].Other",
		)
	})

	t.Run("slice child without index", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Items.Name"),
			"selectorOrder.Items[0].Name",
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[2].Name",
		)
	})

	t.Run("explicit slice element", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Items[1]"),
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[1].Other",
		)
	})

	t.Run("map element", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Lookup[a]"),
			"selectorOrder.Lookup[a].Name",
			"selectorOrder.Lookup[a].Other",
		)
	})

	t.Run("map child without key", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Lookup.Name"),
			"selectorOrder.Lookup[a].Name",
			"selectorOrder.Lookup[b].Name",
		)
	})

	t.Run("leaf only", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Item.Name"),
			"selectorOrder.Item.Name",
		)
	})
}

func TestStructExceptSelectorSubtrees(t *testing.T) {
	v := New()
	input := selectorOrder{
		Item:      &selectorLeaf{},
		ItemExtra: selectorLeaf{},
		Items:     []selectorLeaf{{}, {}, {}},
		Lookup:    map[string]selectorLeaf{"a": {}, "b": {}},
	}

	t.Run("parent does not leak into similarly named sibling", func(t *testing.T) {
		selectorAssertPaths(t, v.StructExcept(input, "Item"),
			"selectorOrder.ItemExtra.Name",
			"selectorOrder.ItemExtra.Other",
			"selectorOrder.Items[0].Name",
			"selectorOrder.Items[0].Other",
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[1].Other",
			"selectorOrder.Items[2].Name",
			"selectorOrder.Items[2].Other",
			"selectorOrder.Lookup[a].Name",
			"selectorOrder.Lookup[a].Other",
			"selectorOrder.Lookup[b].Name",
			"selectorOrder.Lookup[b].Other",
		)
	})

	t.Run("child without index", func(t *testing.T) {
		selectorAssertPaths(t, v.StructExcept(input, "Items.Name"),
			"selectorOrder.Item.Name",
			"selectorOrder.Item.Other",
			"selectorOrder.ItemExtra.Name",
			"selectorOrder.ItemExtra.Other",
			"selectorOrder.Items[0].Other",
			"selectorOrder.Items[1].Other",
			"selectorOrder.Items[2].Other",
			"selectorOrder.Lookup[a].Name",
			"selectorOrder.Lookup[a].Other",
			"selectorOrder.Lookup[b].Name",
			"selectorOrder.Lookup[b].Other",
		)
	})

	t.Run("explicit slice element keeps other required fields", func(t *testing.T) {
		selectorAssertPaths(t, v.StructExcept(input, "Items[0]"),
			"selectorOrder.Item.Name",
			"selectorOrder.Item.Other",
			"selectorOrder.ItemExtra.Name",
			"selectorOrder.ItemExtra.Other",
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[1].Other",
			"selectorOrder.Items[2].Name",
			"selectorOrder.Items[2].Other",
			"selectorOrder.Lookup[a].Name",
			"selectorOrder.Lookup[a].Other",
			"selectorOrder.Lookup[b].Name",
			"selectorOrder.Lookup[b].Other",
		)
	})

	t.Run("map element", func(t *testing.T) {
		selectorAssertPaths(t, v.StructExcept(input, "Lookup[a]"),
			"selectorOrder.Item.Name",
			"selectorOrder.Item.Other",
			"selectorOrder.ItemExtra.Name",
			"selectorOrder.ItemExtra.Other",
			"selectorOrder.Items[0].Name",
			"selectorOrder.Items[0].Other",
			"selectorOrder.Items[1].Name",
			"selectorOrder.Items[1].Other",
			"selectorOrder.Items[2].Name",
			"selectorOrder.Items[2].Other",
			"selectorOrder.Lookup[b].Name",
			"selectorOrder.Lookup[b].Other",
		)
	})
}

func TestPartialSelectorNestedArrays(t *testing.T) {
	v := New()
	input := selectorNested{
		Streams:      [][]selectorLeaf{{{}, {}}, {{}, {}}},
		StreamsExtra: [][]selectorLeaf{{{}, {}}},
	}

	t.Run("parent covers all nested cells", func(t *testing.T) {
		want := make([]string, 0, 8)
		for stream := 0; stream < 2; stream++ {
			for row := 0; row < 2; row++ {
				want = append(want,
					fmt.Sprintf("selectorNested.Streams[%d][%d].Name", stream, row),
					fmt.Sprintf("selectorNested.Streams[%d][%d].Other", stream, row))
			}
		}
		selectorAssertPaths(t, v.StructPartial(input, "Streams"), want...)
	})

	t.Run("child without indexes", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Streams.Name"),
			"selectorNested.Streams[0][0].Name",
			"selectorNested.Streams[0][1].Name",
			"selectorNested.Streams[1][0].Name",
			"selectorNested.Streams[1][1].Name",
		)
	})

	t.Run("one nested element", func(t *testing.T) {
		selectorAssertPaths(t, v.StructPartial(input, "Streams[1][0]"),
			"selectorNested.Streams[1][0].Name",
			"selectorNested.Streams[1][0].Other",
		)
	})
}

func TestPartialSelectorQualifiedErrorPaths(t *testing.T) {
	v := New()
	input := selectorOrder{
		Item:      &selectorLeaf{},
		ItemExtra: selectorLeaf{},
		Items:     []selectorLeaf{{}, {}},
		Lookup:    map[string]selectorLeaf{"a": {}, "b": {}},
	}

	fullErr := v.Struct(input)
	fullPaths := selectorErrorPaths(t, fullErr)

	var hint string
	for _, path := range fullPaths {
		if strings.HasSuffix(path, ".Item.Name") {
			hint = path
			break
		}
	}
	if hint != "selectorOrder.Item.Name" {
		t.Fatalf("unexpected hint path %q", hint)
	}

	selectorAssertPaths(t, v.StructPartial(input, hint), hint)

	wantExcept := make([]string, 0, len(fullPaths)-1)
	for _, path := range fullPaths {
		if path != hint {
			wantExcept = append(wantExcept, path)
		}
	}
	selectorAssertPaths(t, v.StructExcept(input, hint), wantExcept...)
}

func TestPartialSelectorTagNamePaths(t *testing.T) {
	v := New()
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	type taggedLeaf struct {
		Name  string `json:"name" validate:"required"`
		Other string `json:"other" validate:"required"`
	}
	type taggedOrder struct {
		Item      *taggedLeaf           `json:"item" validate:"required"`
		ItemExtra taggedLeaf            `json:"item_extra"`
		Items     []taggedLeaf          `json:"items" validate:"dive"`
		Lookup    map[string]taggedLeaf `json:"lookup" validate:"dive"`
	}

	input := taggedOrder{
		Item:   &taggedLeaf{},
		Items:  []taggedLeaf{{}},
		Lookup: map[string]taggedLeaf{"a": {}},
	}

	var hint string
	for _, err := range v.Struct(input).(ValidationErrors) {
		if err.Namespace() == "taggedOrder.item.name" {
			hint = err.Namespace()
			break
		}
	}
	if hint == "" {
		t.Fatal("tag name namespace was not found")
	}

	selectorAssertPaths(t, v.StructPartial(input, hint), "taggedOrder.Item.Name")
}

func TestPartialSelectorRandomized2000(t *testing.T) {
	rng := rand.New(rand.NewSource(0x2026_1210))
	v := New()

	for round := 0; round < 2000; round++ {
		rows := make([]selectorLeaf, rng.Intn(7))
		extra := make([]selectorLeaf, 1+rng.Intn(4))
		input := selectorRandomForm{Rows: rows, RowsExtra: extra}

		root := "selectorRandomForm"
		qualified := rng.Intn(2) == 0
		rowCount := len(rows)
		extraCount := len(extra)

		var (
			err  error
			want []string
		)

		switch rng.Intn(8) {
		case 0:
			path := "Rows"
			if qualified {
				path = root + "." + path
			}
			err = v.StructPartial(input, path)
			want = selectorRows(root, rowCount)
		case 1:
			path := "Rows.Name"
			if qualified {
				path = root + "." + path
			}
			err = v.StructPartial(input, path)
			for i := 0; i < rowCount; i++ {
				want = append(want, fmt.Sprintf("%s.Rows[%d].Name", root, i))
			}
		case 2:
			if rowCount == 0 {
				continue
			}
			index := rng.Intn(rowCount)
			path := fmt.Sprintf("Rows[%d]", index)
			if qualified {
				path = root + "." + path
			}
			err = v.StructPartial(input, path)
			want = []string{
				fmt.Sprintf("%s.Rows[%d].Name", root, index),
				fmt.Sprintf("%s.Rows[%d].Other", root, index),
			}
		case 3:
			path := "Rows"
			if qualified {
				path = root + "." + path
			}
			err = v.StructExcept(input, path)
			want = selectorExtraRows(root, extraCount)
		case 4:
			path := "Rows.Name"
			if qualified {
				path = root + "." + path
			}
			err = v.StructExcept(input, path)
			for i := 0; i < rowCount; i++ {
				want = append(want, fmt.Sprintf("%s.Rows[%d].Other", root, i))
			}
			want = append(want, selectorExtraRows(root, extraCount)...)
		case 5:
			if rowCount == 0 {
				continue
			}
			index := rng.Intn(rowCount)
			path := fmt.Sprintf("Rows[%d]", index)
			if qualified {
				path = root + "." + path
			}
			err = v.StructExcept(input, path)
			for i := 0; i < rowCount; i++ {
				if i == index {
					continue
				}
				want = append(want,
					fmt.Sprintf("%s.Rows[%d].Name", root, i),
					fmt.Sprintf("%s.Rows[%d].Other", root, i))
			}
			want = append(want, selectorExtraRows(root, extraCount)...)
		case 6:
			path := "Rows[0].Name"
			if qualified {
				path = root + "." + path
			}
			err = v.StructPartial(input, path)
			if rowCount > 0 {
				want = []string{fmt.Sprintf("%s.Rows[0].Name", root)}
			}
		case 7:
			path := "Rows[1]"
			if qualified {
				path = root + "." + path
			}
			err = v.StructExcept(input, path)
			for i := 0; i < rowCount; i++ {
				if i == 1 {
					continue
				}
				want = append(want,
					fmt.Sprintf("%s.Rows[%d].Name", root, i),
					fmt.Sprintf("%s.Rows[%d].Other", root, i))
			}
			want = append(want, selectorExtraRows(root, extraCount)...)
		}

		if got := selectorErrorPaths(t, err); !reflect.DeepEqual(got, selectorSorted(want)) {
			t.Fatalf("round %d: got %v, want %v", round, got, want)
		}
	}
}

func selectorSorted(paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	sort.Strings(paths)
	return paths
}
