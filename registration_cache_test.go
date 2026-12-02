package validator

import (
	"context"
	"sync/atomic"
	"testing"
)

func assertSingleFieldError(t *testing.T, err error, tag string) ValidationErrors {
	t.Helper()

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}

	if len(errs) != 1 {
		t.Fatalf("expected one validation error, got %d: %#v", len(errs), errs)
	}

	if errs[0].Tag() != tag {
		t.Fatalf("expected Tag %q, got %q", tag, errs[0].Tag())
	}

	return errs
}

func TestRegisterValidationReplacementAfterStructCache(t *testing.T) {
	v := New()
	tag := "test_replacement_after_struct_cache"
	var firstCalls atomic.Int32

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		firstCalls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("register first validator: %v", err)
	}

	type cachedStruct struct {
		Field string `validate:"test_replacement_after_struct_cache"`
	}

	value := cachedStruct{Field: "value"}

	if err := v.Struct(value); err != nil {
		t.Fatalf("first validation failed: %v", err)
	}

	if calls := firstCalls.Load(); calls != 1 {
		t.Fatalf("first validator calls = %d, want 1", calls)
	}

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		return false
	}); err != nil {
		t.Fatalf("register replacement validator: %v", err)
	}

	err := v.Struct(value)
	errs := assertSingleFieldError(t, err, tag)
	if errs[0].ActualTag() != tag {
		t.Fatalf("ActualTag = %q, want %q", errs[0].ActualTag(), tag)
	}

	if calls := firstCalls.Load(); calls != 1 {
		t.Fatalf("old validator calls after replacement = %d, want 1", calls)
	}
}

func TestRegisterValidationReplacementAfterTagCache(t *testing.T) {
	v := New()
	tag := "test_replacement_after_tag_cache"

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		return true
	}); err != nil {
		t.Fatalf("register first validator: %v", err)
	}

	if err := v.Var("value", tag); err != nil {
		t.Fatalf("first variable validation failed: %v", err)
	}

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		return false
	}); err != nil {
		t.Fatalf("register replacement validator: %v", err)
	}

	errs := assertSingleFieldError(t, v.Var("value", tag), tag)
	if errs[0].ActualTag() != tag {
		t.Fatalf("ActualTag = %q, want %q", errs[0].ActualTag(), tag)
	}
}

func TestRegisterValidationNilPolicyReplacementAfterCache(t *testing.T) {
	v := New()
	tag := "test_nil_policy_replacement_after_cache"
	var calls atomic.Int32

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		calls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("register first validator: %v", err)
	}

	type cachedStruct struct {
		Field *string `validate:"test_nil_policy_replacement_after_cache"`
	}

	if err := v.Struct(cachedStruct{}); err == nil {
		t.Fatal("expected first nil validation to fail with default non-nil policy")
	} else {
		_ = assertSingleFieldError(t, err, tag)
	}

	if calls := calls.Load(); calls != 0 {
		t.Fatalf("validator calls before nil-policy replacement = %d, want 0", calls)
	}

	if err := v.RegisterValidationCtx(tag, func(_ context.Context, _ FieldLevel) bool {
		calls.Add(1)
		return true
	}, true); err != nil {
		t.Fatalf("register nil-tolerant replacement: %v", err)
	}

	if err := v.Struct(cachedStruct{}); err != nil {
		t.Fatalf("nil-tolerant replacement did not run: %v", err)
	}

	if calls := calls.Load(); calls != 1 {
		t.Fatalf("replacement validator calls = %d, want 1", calls)
	}
}

func TestRegisterValidationReplacementThroughCachedAlias(t *testing.T) {
	v := New()
	alias := "test_replacement_cached_alias"
	rule := "test_replacement_cached_alias_rule"

	v.RegisterAlias(alias, rule)

	if err := v.RegisterValidation(rule, func(FieldLevel) bool {
		return true
	}); err != nil {
		t.Fatalf("register aliased validator: %v", err)
	}

	type cachedStruct struct {
		Field string `validate:"test_replacement_cached_alias"`
	}

	value := cachedStruct{Field: "value"}

	if err := v.Struct(value); err != nil {
		t.Fatalf("first alias validation failed: %v", err)
	}

	if err := v.RegisterValidation(rule, func(FieldLevel) bool {
		return false
	}); err != nil {
		t.Fatalf("register replacement aliased validator: %v", err)
	}

	err := v.Struct(value)
	errs := assertSingleFieldError(t, err, alias)

	if errs[0].ActualTag() != rule {
		t.Fatalf("ActualTag = %q, want %q", errs[0].ActualTag(), rule)
	}
}

func TestRegisterValidationReplacementThroughOrTag(t *testing.T) {
	v := New()
	firstTag := "test_or_replacement_first"
	secondTag := "test_or_replacement_second"
	var oldFirstCalls atomic.Int32
	var newFirstCalls atomic.Int32
	var secondCalls atomic.Int32

	if err := v.RegisterValidation(firstTag, func(FieldLevel) bool {
		oldFirstCalls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("register first OR validator: %v", err)
	}

	if err := v.RegisterValidation(secondTag, func(FieldLevel) bool {
		secondCalls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("register second OR validator: %v", err)
	}

	tag := firstTag + "|" + secondTag

	if err := v.Var("value", tag); err != nil {
		t.Fatalf("first OR validation failed: %v", err)
	}

	if calls := oldFirstCalls.Load(); calls != 1 {
		t.Fatalf("old first OR validator calls = %d, want 1", calls)
	}

	if err := v.RegisterValidation(firstTag, func(FieldLevel) bool {
		newFirstCalls.Add(1)
		return false
	}); err != nil {
		t.Fatalf("register replacement OR validator: %v", err)
	}

	if err := v.Var("value", tag); err != nil {
		t.Fatalf("second OR validation should pass through second alternative: %v", err)
	}

	if calls := oldFirstCalls.Load(); calls != 1 {
		t.Fatalf("old first OR validator calls after replacement = %d, want 1", calls)
	}

	if calls := newFirstCalls.Load(); calls != 1 {
		t.Fatalf("new first OR validator calls = %d, want 1", calls)
	}

	if calls := secondCalls.Load(); calls != 1 {
		t.Fatalf("second OR validator calls = %d, want 1", calls)
	}
}

func TestRegisterValidationNilPolicyReplacementToNonNilAfterCache(t *testing.T) {
	v := New()
	tag := "test_nil_policy_replacement_to_non_nil_after_cache"
	var calls atomic.Int32

	if err := v.RegisterValidationCtx(tag, func(_ context.Context, _ FieldLevel) bool {
		calls.Add(1)
		return true
	}, true); err != nil {
		t.Fatalf("register nil-tolerant validator: %v", err)
	}

	type cachedStruct struct {
		Field *string `validate:"test_nil_policy_replacement_to_non_nil_after_cache"`
	}

	if err := v.Struct(cachedStruct{}); err != nil {
		t.Fatalf("first nil-tolerant validation failed: %v", err)
	}

	if calls := calls.Load(); calls != 1 {
		t.Fatalf("first validator calls = %d, want 1", calls)
	}

	if err := v.RegisterValidation(tag, func(FieldLevel) bool {
		calls.Add(1)
		return true
	}); err != nil {
		t.Fatalf("register non-nil replacement: %v", err)
	}

	_ = assertSingleFieldError(t, v.Struct(cachedStruct{}), tag)

	if calls := calls.Load(); calls != 1 {
		t.Fatalf("validator calls after non-nil replacement = %d, want 1", calls)
	}
}
