package squirrel

import (
	"bytes"
	"fmt"
	"strings"
)

// PlaceholderFormat is the interface that wraps the ReplacePlaceholders method.
//
// ReplacePlaceholders takes a SQL statement and replaces each question mark
// placeholder with a placeholder specific to the database engine.
type PlaceholderFormat interface {
	ReplacePlaceholders(sql string) (string, error)
}

type questionFormat struct{}

func (questionFormat) ReplacePlaceholders(sql string) (string, error) {
	return sql, nil
}

type dollarFormat struct{}

func (dollarFormat) ReplacePlaceholders(sql string) (string, error) {
	buf := &bytes.Buffer{}
	placeholderCount := 1
	for i := 0; i < len(sql); {
		if sql[i] == '?' {
			fmt.Fprintf(buf, "$%d", placeholderCount)
			placeholderCount++
			i++
		} else if sql[i] == '$' && i+1 < len(sql) && sql[i+1] >= '0' && sql[i+1] <= '9' {
			i++
			for i < len(sql) && sql[i] >= '0' && sql[i] <= '9' {
				i++
			}
			fmt.Fprintf(buf, "$%d", placeholderCount)
			placeholderCount++
		} else {
			buf.WriteByte(sql[i])
			i++
		}
	}
	return buf.String(), nil
}

type colonFormat struct{}

func (colonFormat) ReplacePlaceholders(sql string) (string, error) {
	buf := &bytes.Buffer{}
	placeholderCount := 1
	for i := 0; i < len(sql); {
		if sql[i] == '?' {
			fmt.Fprintf(buf, ":%d", placeholderCount)
			placeholderCount++
			i++
		} else if sql[i] == ':' && i+1 < len(sql) && sql[i+1] >= '0' && sql[i+1] <= '9' {
			i++
			for i < len(sql) && sql[i] >= '0' && sql[i] <= '9' {
				i++
			}
			fmt.Fprintf(buf, ":%d", placeholderCount)
			placeholderCount++
		} else {
			buf.WriteByte(sql[i])
			i++
		}
	}
	return buf.String(), nil
}

type atQuestionFormat struct{}

func (atQuestionFormat) ReplacePlaceholders(sql string) (string, error) {
	buf := &bytes.Buffer{}
	placeholderCount := 1
	for i := 0; i < len(sql); {
		if sql[i] == '?' {
			fmt.Fprintf(buf, "@p%d", placeholderCount)
			placeholderCount++
			i++
		} else if sql[i] == '@' && i+2 < len(sql) && sql[i+1] == 'p' && sql[i+2] >= '0' && sql[i+2] <= '9' {
			i += 2
			for i < len(sql) && sql[i] >= '0' && sql[i] <= '9' {
				i++
			}
			fmt.Fprintf(buf, "@p%d", placeholderCount)
			placeholderCount++
		} else {
			buf.WriteByte(sql[i])
			i++
		}
	}
	return buf.String(), nil
}

// Question is a PlaceholderFormat that leaves question marks as-is.
var Question = questionFormat{}

// Dollar is a PlaceholderFormat that replaces question marks with dollar signs and numbers (e.g. $1, $2).
var Dollar = dollarFormat{}

// Colon is a PlaceholderFormat that replaces question marks with colon-prefixed numbers (e.g. :1, :2).
var Colon = colonFormat{}

// AtQuestion is a PlaceholderFormat that replaces question marks with @p-prefixed numbers (e.g. @p1, @p2).
var AtQuestion = atQuestionFormat{}
