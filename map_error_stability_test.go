package validator

import (
	"reflect"
	"strings"
	"testing"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
)

type mapKeyValueNamesForm struct {
	Labels map[string]string `json:"labels" validate:"dive,keys,eq=ok,endkeys,eq=good"`
}

type mapAggregationStructLevelForm struct {
	Code string
}

type mapPrefixInnerForm struct {
	Labels map[string]string `validate:"dive,keys,eq=ok,endkeys,eq=good"`
}

type mapPrefixOuterForm struct {
	Inner *mapPrefixInnerForm
}

func TestMapTraversalOrderIsStableAcrossRuns(t *testing.T) {
	validate := New()
	data := map[string]string{
		"zebra":  "z",
		"alpha":  "a",
		"middle": "m",
		"beta":   "b",
	}
	tag := "dive,keys,eq=allowed,endkeys,eq=allowed"

	want := []string{
		"[alpha].key", "[alpha].value",
		"[beta].key", "[beta].value",
		"[middle].key", "[middle].value",
		"[zebra].key", "[zebra].value",
	}

	var first []string
	for run := 0; run < 100; run++ {
		err := validate.Var(data, tag)
		if err == nil {
			t.Fatalf("run %d: expected validation errors", run)
		}

		errs := err.(ValidationErrors)
		got := make([]string, len(errs))
		for i, fieldErr := range errs {
			got[i] = fieldErr.Namespace()
		}

		if run == 0 {
			first = got
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("first order = %#v, want %#v", got, want)
			}
			continue
		}

		if !reflect.DeepEqual(got, first) {
			t.Fatalf("run %d order changed:\nfirst: %#v\nrun:   %#v", run, first, got)
		}
	}
}

func TestMapKeyAndValueErrorsUseDistinctNamesAndTailLengths(t *testing.T) {
	validate := New()
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		return field.Tag.Get("json")
	})

	form := mapKeyValueNamesForm{
		Labels: map[string]string{"bad-key": "bad-value"},
	}

	err := validate.Struct(form)
	if err == nil {
		t.Fatal("expected validation errors")
	}

	errs := err.(ValidationErrors)
	if len(errs) != 2 {
		t.Fatalf("len(errs) = %d, want 2: %v", len(errs), errs)
	}

	keyNamespace := "mapKeyValueNamesForm.labels[bad-key].key"
	valueNamespace := "mapKeyValueNamesForm.labels[bad-key].value"

	if errs[0].Namespace() != keyNamespace || errs[1].Namespace() != valueNamespace {
		t.Fatalf("error order = %q, %q; want %q, %q", errs[0].Namespace(), errs[1].Namespace(), keyNamespace, valueNamespace)
	}

	keyErr := errs[0]
	valueErr := errs[1]

	if keyErr.Field() != "labels[bad-key].key" {
		t.Fatalf("key Field() = %q", keyErr.Field())
	}
	if keyErr.StructField() != "Labels[bad-key].key" {
		t.Fatalf("key StructField() = %q", keyErr.StructField())
	}
	if keyErr.StructNamespace() != "mapKeyValueNamesForm.Labels[bad-key].key" {
		t.Fatalf("key StructNamespace() = %q", keyErr.StructNamespace())
	}
	if keyErr.Tag() != "eq" {
		t.Fatalf("key Tag() = %q", keyErr.Tag())
	}

	if valueErr.Field() != "labels[bad-key].value" {
		t.Fatalf("value Field() = %q", valueErr.Field())
	}
	if valueErr.StructField() != "Labels[bad-key].value" {
		t.Fatalf("value StructField() = %q", valueErr.StructField())
	}
	if valueErr.StructNamespace() != "mapKeyValueNamesForm.Labels[bad-key].value" {
		t.Fatalf("value StructNamespace() = %q", valueErr.StructNamespace())
	}
	if valueErr.Tag() != "eq" {
		t.Fatalf("value Tag() = %q", valueErr.Tag())
	}

	for _, fieldErr := range errs {
		if fieldErr.Namespace() == "mapKeyValueNamesForm.labels[bad-key]" {
			t.Fatal("key and value still share the old map-entry namespace")
		}
	}
}

func TestValidationErrorsTranslateMergesSameNamespaceInOrder(t *testing.T) {
	validate := New()
	translator, _ := ut.New(en.New(), en.New()).GetTranslator("en")

	first := &fieldError{
		v:              validate,
		tag:            "duplicate_one",
		actualTag:      "duplicate_one",
		ns:             "Form.Code",
		structNs:       "Form.Code",
		fieldLen:       len("Code"),
		structfieldLen: len("Code"),
	}
	second := &fieldError{
		v:              validate,
		tag:            "duplicate_two",
		actualTag:      "duplicate_two",
		ns:             "Form.Code",
		structNs:       "Form.Code",
		fieldLen:       len("Code"),
		structfieldLen: len("Code"),
	}

	errs := ValidationErrors{first, second}
	translated := errs.Translate(translator)

	if len(translated) != 1 {
		t.Fatalf("len(translated) = %d, want 1: %#v", len(translated), translated)
	}

	want := first.Error() + validationMessageSeparator + second.Error()
	if got := translated["Form.Code"]; got != want {
		t.Fatalf("merged translation = %q, want %q", got, want)
	}
}

func TestStructLevelDuplicateReportsKeepBothErrorsAndMerge(t *testing.T) {
	validate := New()
	validate.RegisterStructValidation(func(sl StructLevel) {
		sl.ReportError("Code value", "Code", "Code", "duplicate_one", "")
		sl.ReportError("Code value", "Code", "Code", "duplicate_two", "")
	}, mapAggregationStructLevelForm{})

	err := validate.Struct(mapAggregationStructLevelForm{})
	if err == nil {
		t.Fatal("expected struct-level errors")
	}

	errs := err.(ValidationErrors)
	if len(errs) != 2 {
		t.Fatalf("len(errs) = %d, want 2: %v", len(errs), errs)
	}

	namespace := "mapAggregationStructLevelForm.Code"
	for _, fieldErr := range errs {
		if fieldErr.Namespace() != namespace || fieldErr.Field() != "Code" {
			t.Fatalf("unexpected error name: namespace=%q field=%q", fieldErr.Namespace(), fieldErr.Field())
		}
	}

	translator, _ := ut.New(en.New(), en.New()).GetTranslator("en")
	translated := errs.Translate(translator)
	if len(translated) != 1 {
		t.Fatalf("len(translated) = %d, want 1", len(translated))
	}

	messages := translated[namespace]
	if messages == "" || !strings.Contains(messages, "duplicate_one") || !strings.Contains(messages, "duplicate_two") {
		t.Fatalf("merged message %q does not contain both reports", messages)
	}
}

func TestReportValidationErrorsPreservesMapKeyAndValueTails(t *testing.T) {
	validate := New()
	validate.RegisterStructValidation(func(sl StructLevel) {
		outer := sl.Current().Interface().(mapPrefixOuterForm)
		innerErrs := sl.Validator().Struct(outer.Inner)
		if innerErrs != nil {
			sl.ReportValidationErrors("Inner.", "Inner.", innerErrs.(ValidationErrors))
		}
	}, mapPrefixOuterForm{})

	form := mapPrefixOuterForm{
		Inner: &mapPrefixInnerForm{Labels: map[string]string{"bad-key": "bad-value"}},
	}

	err := validate.Struct(form)
	if err == nil {
		t.Fatal("expected validation errors")
	}

	errs := err.(ValidationErrors)
	var keyTails, valueTails int
	for _, fieldErr := range errs {
		field := fieldErr.Field()
		switch {
		case field == "Labels[bad-key].key":
			keyTails++
		case field == "Labels[bad-key].value":
			valueTails++
		}
	}

	if keyTails != 2 || valueTails != 2 {
		t.Fatalf("keyTails=%d valueTails=%d, want 2 each; errors=%v", keyTails, valueTails, errs)
	}
}
