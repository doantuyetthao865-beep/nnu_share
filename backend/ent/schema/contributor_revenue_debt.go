package schema

import (
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ContributorRevenueDebt tracks unpaid reversal amounts without forcing a negative balance.
type ContributorRevenueDebt struct {
	ent.Schema
}

func (ContributorRevenueDebt) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contributor_revenue_debts"}}
}

func (ContributorRevenueDebt) Mixin() []ent.Mixin {
	return []ent.Mixin{mixins.TimeMixin{}}
}

func (ContributorRevenueDebt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		field.Int64("source_ledger_id"),
		field.Float("amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("remaining_amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.String("status").MaxLen(20).Default("open"),
		field.Time("settled_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ContributorRevenueDebt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("source_ledger_id").Unique(),
		index.Fields("user_id", "status"),
	}
}
