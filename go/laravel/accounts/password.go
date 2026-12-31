package accounts

import "go.laravel.com/validation/rule"

// NoZeroByte goes with every new password. Go hashes a zero byte like any
// other, but many languages refuse it or stop there, and the helpdesk is written
// in more than one.
var NoZeroByte = rule.NotRegex(`\x00`)
