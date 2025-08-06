package memdbschema

import "github.com/hashicorp/go-memdb"

var ProjectSchema = &memdb.TableSchema{
	Name: "project",
	Indexes: map[string]*memdb.IndexSchema{
		"id":{
			Name: "id",
			Unique: true,
			Indexer: &memdb.StringFieldIndex{Field: "ProjectId"},
		},
	},
}