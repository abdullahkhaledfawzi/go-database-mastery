// Input Validation — Defense in Depth
//
// Input validation is the first line of defense against injection attacks.
// Even when using parameterized queries, validating input provides an
// additional security layer (defense in depth).

package main

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// ============================================================
// 1. LENGTH VALIDATION
// ============================================================
// Prevents buffer overflow attacks and ensures data fits in DB columns.

func validateLength(input string, minLen, maxLen int) error {
	runes := []rune(input)
	length := len(runes)

	if length < minLen {
		return fmt.Errorf("input too short: %d chars (minimum %d)", length, minLen)
	}
	if length > maxLen {
		return fmt.Errorf("input too long: %d chars (maximum %d)", length, maxLen)
	}
	return nil
}

// ============================================================
// 2. CHARACTER VALIDATION (Whitelist)
// ============================================================
// Only allow specific characters — reject everything else.

var (
	// Only letters, digits, underscores, hyphens
	alphanumericPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

	// Only letters, digits, underscores, hyphens, dots (for usernames)
	usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{1,30}$`)

	// No special characters — safe for SQL identifiers
	sqlSafePattern = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

	// Only hex characters
	hexPattern = regexp.MustCompile(`^[0-9a-fA-F]+$`)
)

func validateAlphanumeric(input string) error {
	if !alphanumericPattern.MatchString(input) {
		return fmt.Errorf("input contains non-alphanumeric characters: %q", input)
	}
	return nil
}

func validateUsername(input string) error {
	if !usernamePattern.MatchString(input) {
		return fmt.Errorf("invalid username format: must start with letter/digit, contain only letters/digits/._-")
	}
	return nil
}

func validateSQLSafe(input string) error {
	if !sqlSafePattern.MatchString(input) {
		return fmt.Errorf("input contains unsafe characters for SQL: %q", input)
	}
	return nil
}

func validateHex(input string) error {
	if !hexPattern.MatchString(input) {
		return fmt.Errorf("input contains non-hex characters: %q", input)
	}
	return nil
}

// ============================================================
// 3. EMAIL VALIDATION
// ============================================================
// Basic email validation — not RFC 5322 complete but practical.

var emailPattern = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func validateEmail(email string) error {
	if len(email) == 0 {
		return fmt.Errorf("email must not be empty")
	}
	if len(email) > 254 {
		return fmt.Errorf("email too long (max 254 characters)")
	}
	if !emailPattern.MatchString(email) {
		return fmt.Errorf("invalid email format: %q", email)
	}
	// Additional checks
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return fmt.Errorf("email must contain exactly one @")
	}
	local, domain := parts[0], parts[1]
	if len(local) == 0 || len(local) > 64 {
		return fmt.Errorf("invalid email local part length")
	}
	if len(domain) == 0 || len(domain) > 253 {
		return fmt.Errorf("invalid email domain length")
	}
	if strings.HasPrefix(domain, "-") || strings.HasSuffix(domain, "-") {
		return fmt.Errorf("email domain cannot start or end with hyphen")
	}
	return nil
}

// ============================================================
// 4. SQL-SAFE VALIDATION
// ============================================================
// Ensure input contains no SQL special characters.
// This is a BACKUP defense — always use parameterized queries too.

var sqlSpecialChars = `';"--\/\\%_`

func validateNoSQLSpecialChars(input string) error {
	for _, char := range input {
		if strings.ContainsRune(sqlSpecialChars, char) {
			return fmt.Errorf("input contains SQL special character: %q", char)
		}
	}
	return nil
}

// ============================================================
// 5. COMPREHENSIVE INPUT VALIDATOR
// ============================================================
// A validation library pattern with multiple rules.

type ValidationRule struct {
	Name    string
	Validate func(string) error
}

type InputValidator struct {
	Rules []ValidationRule
}

func NewInputValidator() *InputValidator {
	return &InputValidator{
		Rules: make([]ValidationRule, 0),
	}
}

func (v *InputValidator) AddRule(name string, validate func(string) error) *InputValidator {
	v.Rules = append(v.Rules, ValidationRule{Name: name, Validate: validate})
	return v
}

func (v *InputValidator) Validate(input string) []string {
	var errors []string
	for _, rule := range v.Rules {
		if err := rule.Validate(input); err != nil {
			errors = append(errors, fmt.Sprintf("[%s] %v", rule.Name, err))
		}
	}
	return errors
}

func (v *InputValidator) IsValid(input string) bool {
	return len(v.Validate(input)) == 0
}

// ============================================================
// 6. SANITIZATION FUNCTIONS
// ============================================================
// Clean input by removing or escaping dangerous characters.

// StripHTML removes HTML tags from input.
func StripHTML(input string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(input, "")
}

// StripControlChars removes control characters.
func StripControlChars(input string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, input)
}

// NormalizeWhitespace replaces multiple whitespace with single space.
func NormalizeWhitespace(input string) string {
	re := regexp.MustCompile(`\s+`)
	return strings.TrimSpace(re.ReplaceAllString(input, " "))
}

// EscapeHTML escapes HTML special characters.
func EscapeHTML(input string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&#x27;",
	)
	return replacer.Replace(input)
}

// ============================================================
// 7. NUMERIC VALIDATION
// ============================================================

func validatePositiveInt(input string) (int, error) {
	if len(input) == 0 {
		return 0, fmt.Errorf("input must not be empty")
	}

	n := 0
	for _, r := range input {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("input is not a valid positive integer: %q", input)
		}
		n = n*10 + int(r-'0')
		if n > 1000000 {
			return 0, fmt.Errorf("input too large (max 1000000)")
		}
	}
	return n, nil
}

// ============================================================
// 8. SLICE/TUPLE VALIDATION
// ============================================================

func ValidateStringSlice(items []string, maxItems int, itemValidator func(string) error) error {
	if len(items) == 0 {
		return fmt.Errorf("slice must not be empty")
	}
	if len(items) > maxItems {
		return fmt.Errorf("too many items: %d (max %d)", len(items), maxItems)
	}
	for i, item := range items {
		if err := itemValidator(item); err != nil {
			return fmt.Errorf("item %d invalid: %w", i, err)
		}
	}
	return nil
}

// ============================================================
// MAIN — Demonstrate All Validation Patterns
// ============================================================

func main() {
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println("  INPUT VALIDATION — Defense in Depth")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println()

	// ─── 1. Length Validation ──────────────────────────────────
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  1. LENGTH VALIDATION")
	fmt.Println(strings.Repeat("-", 70))

	lengthTests := []struct {
		input  string
		min, max int
	}{
		{"hello", 1, 100},
		{"a", 3, 100},
		{"this is a very long string that exceeds the maximum", 1, 20},
		{"", 1, 100},
	}

	for _, test := range lengthTests {
		err := validateLength(test.input, test.min, test.max)
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ %v", err)
		}
		fmt.Printf("  %q (min=%d, max=%d) → %s\n", test.input, test.min, test.max, status)
	}

	// ─── 2. Character Validation ───────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  2. CHARACTER VALIDATION (Whitelist)")
	fmt.Println(strings.Repeat("-", 70))

	charTests := []struct {
		input     string
		validator func(string) error
		name      string
	}{
		{"hello_world-123", validateAlphanumeric, "alphanumeric"},
		{"hello world!", validateAlphanumeric, "alphanumeric"},
		{"admin_user", validateUsername, "username"},
		{"admin user", validateUsername, "username"},
		{"123_user", validateSQLSafe, "sql_safe"},
		{"user; DROP TABLE", validateSQLSafe, "sql_safe"},
		{"deadbeef", validateHex, "hex"},
		{"xyz123", validateHex, "hex"},
	}

	for _, test := range charTests {
		err := test.validator(test.input)
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ %v", err)
		}
		fmt.Printf("  [%s] %q → %s\n", test.name, test.input, status)
	}

	// ─── 3. Email Validation ───────────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  3. EMAIL VALIDATION")
	fmt.Println(strings.Repeat("-", 70))

	emailTests := []string{
		"user@example.com",
		"admin@company.co.uk",
		"invalid-email",
		"@missing-local.com",
		"user@",
		"very.long.email.address.that.exceeds.the.maximum.length.allowed@domain.com",
		"user name@example.com",
		"user@example",
	}

	for _, email := range emailTests {
		err := validateEmail(email)
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ %v", err)
		}
		fmt.Printf("  %q → %s\n", email, status)
	}

	// ─── 4. SQL-Safe Validation ────────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  4. SQL-SAFE VALIDATION")
	fmt.Println(strings.Repeat("-", 70))

	sqlTests := []string{
		"alice",
		"admin'--",
		"1; DROP TABLE users",
		"user\" OR \"1\"=\"1",
		"normal_value",
		"value WITH spaces",
	}

	for _, input := range sqlTests {
		err := validateNoSQLSpecialChars(input)
		status := "✓ SAFE"
		if err != nil {
			status = fmt.Sprintf("✗ REJECTED: %v", err)
		}
		fmt.Printf("  %q → %s\n", input, status)
	}

	// ─── 5. Validation Library Pattern ─────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  5. COMPREHENSIVE VALIDATOR (Library Pattern)")
	fmt.Println(strings.Repeat("-", 70))

	// Create a validator for usernames
	usernameValidator := NewInputValidator().
		AddRule("required", func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("must not be empty")
			}
			return nil
		}).
		AddRule("length", func(s string) error {
			return validateLength(s, 3, 30)
		}).
		AddRule("alphanumeric", func(s string) error {
			return validateUsername(s)
		}).
		AddRule("no_admin", func(s string) error {
			if strings.ToLower(s) == "admin" {
				return fmt.Errorf("'admin' is a reserved username")
			}
			return nil
		})

	validatorTests := []string{
		"alice",
		"admin",
		"ab",
		"valid_user_123",
		"invalid user!",
	}

	for _, input := range validatorTests {
		errors := usernameValidator.Validate(input)
		if len(errors) == 0 {
			fmt.Printf("  %q → ✓ VALID\n", input)
		} else {
			fmt.Printf("  %q → ✗ INVALID:\n", input)
			for _, e := range errors {
				fmt.Printf("      %s\n", e)
			}
		}
	}

	// ─── 6. Sanitization ───────────────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  6. SANITIZATION FUNCTIONS")
	fmt.Println(strings.Repeat("-", 70))

	sanitizeTests := []struct {
		input    string
		function string
		handler  func(string) string
	}{
		{"<script>alert('xss')</script>", "StripHTML", StripHTML},
		{"hello\x00\x01\x02world", "StripControlChars", StripControlChars},
		{"hello    world   foo", "NormalizeWhitespace", NormalizeWhitespace},
		{"<b>bold</b> & \"quoted\"", "EscapeHTML", EscapeHTML},
	}

	for _, test := range sanitizeTests {
		result := test.handler(test.input)
		fmt.Printf("  [%s]\n", test.function)
		fmt.Printf("    Input:  %q\n", test.input)
		fmt.Printf("    Output: %q\n\n", result)
	}

	// ─── 7. Numeric Validation ─────────────────────────────────
	fmt.Println(strings.Repeat("-", 70))
	fmt.Println("  7. NUMERIC VALIDATION")
	fmt.Println(strings.Repeat("-", 70))

	numericTests := []string{
		"123",
		"0",
		"9999999",
		"1000001",
		"abc",
		"-123",
		"12.34",
		"",
	}

	for _, input := range numericTests {
		n, err := validatePositiveInt(input)
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ %v", err)
		} else {
			status = fmt.Sprintf("✓ VALID (value=%d)", n)
		}
		fmt.Printf("  %q → %s\n", input, status)
	}

	// ─── 8. Slice Validation ───────────────────────────────────
	fmt.Println("\n" + strings.Repeat("-", 70))
	fmt.Println("  8. SLICE/TUPLE VALIDATION")
	fmt.Println(strings.Repeat("-", 70))

	sliceTests := [][]string{
		{"alice", "bob"},
		{"alice", "", "bob"},
		{"a", "b", "c", "d", "e", "f"},
		{},
	}

	for _, slice := range sliceTests {
		err := ValidateStringSlice(slice, 5, func(s string) error {
			if len(s) == 0 {
				return fmt.Errorf("must not be empty")
			}
			return nil
		})
		status := "✓ VALID"
		if err != nil {
			status = fmt.Sprintf("✗ %v", err)
		}
		fmt.Printf("  %v → %s\n", slice, status)
	}

	// ─── Summary ───────────────────────────────────────────────
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Println("  DEFENSE IN DEPTH SUMMARY")
	fmt.Println(strings.Repeat("=", 70))
	fmt.Println(`
  Input validation is ONE layer of defense. Always combine with:

  1. Parameterized queries (SQL injection prevention)
  2. Type validation (NoSQL injection prevention)
  3. Input validation (this module)
  4. Output encoding (XSS prevention)
  5. Access control (authorization)
  6. Monitoring & logging (detect attacks)

  Best practices:
  ✅ Whitelist > Blacklist (allow what's expected, reject everything else)
  ✅ Validate on the server (client-side validation can be bypassed)
  ✅ Validate early (reject bad input before processing)
  ✅ Use libraries (don't write your own crypto or validation when possible)
  ✅ Log validation failures (detect attack attempts)
  ✅ Never trust user input (assume all input is hostile)`)
}


