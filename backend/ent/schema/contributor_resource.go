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

// ContributorResource links an existing account to its contributor owner and review state.
type ContributorResource struct {
	ent.Schema
}

func (ContributorResource) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contributor_resources"}}
}

func (ContributorResource) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("group_id"),
		field.Int64("account_id"),
		field.Int64("owner_user_id"),
		field.String("review_status").MaxLen(20).Default("pending"),
		field.Int("resource_version").Default(1),
		field.Time("submitted_at").Immutable().Default(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("reviewed_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Int64("reviewed_by").Optional().Nillable(),
		field.String("disabled_reason").SchemaType(map[string]string{dialect.Postgres: "text"}).Default(""),
		field.Time("created_at").Immutable().Default(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ContributorResource) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("account_id").Unique(),
		index.Fields("group_id", "review_status"),
		index.Fields("owner_user_id", "review_status"),
	}
}
