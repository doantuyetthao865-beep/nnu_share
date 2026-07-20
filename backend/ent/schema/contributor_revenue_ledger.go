package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ContributorRevenueLedger is an append-only financial snapshot for contributor sharing.
type ContributorRevenueLedger struct {
	ent.Schema
}

func (ContributorRevenueLedger) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contributor_revenue_ledger"}}
}

func (ContributorRevenueLedger) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("usage_log_id").Optional().Nillable(),
		field.String("request_id").MaxLen(128),
		field.Int64("api_key_id"),
		field.Int64("group_id").Optional().Nillable(),
		field.Int64("account_id").Optional().Nillable(),
		field.Int64("owner_user_id"),
		field.String("entry_type").MaxLen(20),
		field.Float("gross_amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).Default(0),
		field.Float("rebate_rate_percent").SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}).Default(0),
		field.Float("rebate_amount").SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("balance_before").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("balance_after").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Int64("reversal_of").Optional().Nillable(),
		field.Time("created_at").Immutable().Default(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ContributorRevenueLedger) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("request_id", "api_key_id", "owner_user_id", "entry_type").Unique(),
		index.Fields("owner_user_id", "created_at"),
		index.Fields("group_id", "created_at"),
		index.Fields("usage_log_id"),
	}
}
