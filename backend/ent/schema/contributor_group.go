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

// ContributorGroup stores the user-owned configuration layered on an existing group.
type ContributorGroup struct {
	ent.Schema
}

func (ContributorGroup) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contributor_groups"}}
}

func (ContributorGroup) Mixin() []ent.Mixin {
	return []ent.Mixin{mixins.TimeMixin{}}
}

func (ContributorGroup) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("group_id"),
		field.Int64("creator_user_id"),
		field.String("review_mode").MaxLen(32).Default("trusted_after_approval"),
		field.String("review_status").MaxLen(20).Default("draft"),
		field.Float("proposed_rate_multiplier").SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}).Default(1),
		field.Float("approved_rate_multiplier").SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}).Default(1),
		field.Float("rebate_rate_percent").SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}).Default(90),
		field.Time("approved_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Int64("approved_by").Optional().Nillable(),
		field.String("rejection_reason").SchemaType(map[string]string{dialect.Postgres: "text"}).Default(""),
	}
}

func (ContributorGroup) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id").Unique(),
		index.Fields("review_status"),
		index.Fields("creator_user_id"),
	}
}
