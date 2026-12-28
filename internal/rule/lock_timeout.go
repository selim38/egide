package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// LockWithoutTimeout signale une instruction qui demande un verrou fort sur une table existante sans borne
// à son attente. Les index n'y sont pas : leurs règles conseillent CONCURRENTLY, qui évite ce verrou.
var LockWithoutTimeout = Rule{
	ID:      "verrou-sans-lock-timeout",
	Summary: "Une migration qui attend son verrou abandonne avant de bloquer l'application.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		if ctx.LockWaitBounded() {
			return nil
		}
		command, tables := stronglyLocked(stmt)
		var issues []Issue
		for _, table := range tables {
			if ctx.CreatedHere(table) {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"%s sur %q sans lock_timeout : tant qu'une transaction en cours le fait attendre, les requêtes qui arrivent sur la table attendent derrière lui, sans limite de durée.",
					command, table.GetRelname()),
				Advice: "Commencer la migration par SET lock_timeout = '5s' : si le verrou n'arrive pas à temps, elle échoue, les requêtes repartent, et on la relance.",
			})
		}
		return issues
	},
}

// stronglyLocked renvoie les tables qu'une instruction verrouille au point de bloquer au moins les écritures.
func stronglyLocked(stmt *pg_query.Node) (command string, tables []*pg_query.RangeVar) {
	if alter := stmt.GetAlterTableStmt(); alter != nil && alter.GetObjtype() == pg_query.ObjectType_OBJECT_TABLE {
		for _, node := range alter.GetCmds() {
			if !weakLock(node.GetAlterTableCmd()) {
				return "ALTER TABLE", []*pg_query.RangeVar{alter.GetRelation()}
			}
		}
	}
	if rename := stmt.GetRenameStmt(); rename != nil && renamesInTable(rename) {
		return "ALTER TABLE … RENAME", []*pg_query.RangeVar{rename.GetRelation()}
	}
	if drop := stmt.GetDropStmt(); drop.GetRemoveType() == pg_query.ObjectType_OBJECT_TABLE {
		for _, object := range drop.GetObjects() {
			schema, name := qualifiedName(object)
			tables = append(tables, &pg_query.RangeVar{Schemaname: schema, Relname: name})
		}
		return "DROP TABLE", tables
	}
	for _, node := range stmt.GetTruncateStmt().GetRelations() {
		tables = append(tables, node.GetRangeVar())
	}
	return "TRUNCATE", tables
}

// weakLock reconnaît les formes d'ALTER TABLE qui ne prennent qu'un verrou SHARE UPDATE EXCLUSIVE : lectures
// et écritures passent, même pendant qu'il attend. La liste vient de la documentation d'ALTER TABLE.
func weakLock(cmd *pg_query.AlterTableCmd) bool {
	switch cmd.GetSubtype() {
	case pg_query.AlterTableType_AT_ValidateConstraint,
		pg_query.AlterTableType_AT_SetStatistics,
		pg_query.AlterTableType_AT_SetOptions,
		pg_query.AlterTableType_AT_ResetOptions,
		pg_query.AlterTableType_AT_SetRelOptions,
		pg_query.AlterTableType_AT_ResetRelOptions,
		pg_query.AlterTableType_AT_ClusterOn,
		pg_query.AlterTableType_AT_DropCluster,
		pg_query.AlterTableType_AT_AttachPartition:
		return true
	case pg_query.AlterTableType_AT_DetachPartition:
		return cmd.GetDef().GetPartitionCmd().GetConcurrent()
	default:
		return false
	}
}

// renamesInTable indique si un RENAME touche une table, une de ses colonnes ou une de ses contraintes.
func renamesInTable(rename *pg_query.RenameStmt) bool {
	switch rename.GetRenameType() {
	case pg_query.ObjectType_OBJECT_TABLE, pg_query.ObjectType_OBJECT_TABCONSTRAINT:
		return true
	case pg_query.ObjectType_OBJECT_COLUMN:
		return rename.GetRelationType() == pg_query.ObjectType_OBJECT_TABLE
	default:
		return false
	}
}
