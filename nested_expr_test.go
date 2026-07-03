package squirrel

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestNestedExprRepeatedSubqueriesPostgres(t *testing.T) {
	subquery := Select("id").From("users").Where(Eq{"status": "active"})

	query := Select("name").
		From("organizations").
		Where(Expr("owner_id IN (?) OR creator_id IN (?)", subquery, subquery)).
		PlaceholderFormat(Dollar)

	sql, args, err := query.ToSql()
	assert.NoError(t, err)

	expectedSQL := "SELECT name FROM organizations WHERE owner_id IN ((SELECT id FROM users WHERE status = $1)) OR creator_id IN ((SELECT id FROM users WHERE status = $2))"
	expectedArgs := []interface{}{"active", "active"}

	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, expectedArgs, args)
}

func TestNestedExprRepeatedSubqueriesPostgresWithSubqueryDollar(t *testing.T) {
	subquery := Select("id").From("users").Where(Eq{"status": "active"}).PlaceholderFormat(Dollar)

	query := Select("name").
		From("organizations").
		Where(Expr("owner_id IN (?) OR creator_id IN (?)", subquery, subquery)).
		PlaceholderFormat(Dollar)

	sql, args, err := query.ToSql()
	assert.NoError(t, err)

	expectedSQL := "SELECT name FROM organizations WHERE owner_id IN ((SELECT id FROM users WHERE status = $1)) OR creator_id IN ((SELECT id FROM users WHERE status = $2))"
	expectedArgs := []interface{}{"active", "active"}

	assert.Equal(t, expectedSQL, sql)
	assert.Equal(t, expectedArgs, args)
}
