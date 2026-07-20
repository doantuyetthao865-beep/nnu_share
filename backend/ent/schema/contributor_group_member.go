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

// ContributorGroupMember tracks invitations and membership permissions.
type ContributorGroupMember struct {
	ent.Schema
}

func (ContributorGroupMember) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "contributor_group_members"}}
}

func (ContributorGroupMember) Mixin() []ent.Mixin {
	return []ent.Mixin{mixins.TimeMixin{}}
}

func (ContributorGroupMember) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("group_id"),
		field.Int64("user_id"),
		field.String("role").MaxLen(20).Default("member"),
		field.String("status").MaxLen(20).Default("invited"),
		field.Int64("invited_by").Optional().Nillable(),
		field.Time("joined_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("removed_at").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ContributorGroupMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group_id", "user_id").Unique(),
		index.Fields("user_id", "status"),
		index.Fields("group_id", "status"),
	}
}
