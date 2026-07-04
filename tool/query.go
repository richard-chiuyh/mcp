package tool

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"mcp/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/mcp"
	"vitess.io/vitess/go/vt/sqlparser"
)

type QueryIn struct {
	Name  string `json:"name" jsonschema:"指定要查询的数据库连接"`
	Query string `json:"query" jsonschema:"查询语句"`
}

type QueryOut struct {
	Result string `json:"result" jsonschema:"查询结果"`
}

func registerQueryTool(s mcp.McpServer, svc *svc.ServiceContext) {
	tool := &mcp.Tool{
		Name:        "query",
		Description: "对指定的数据库连接执行SQL查询",
	}
	mcp.AddTool(s, tool,
		func(ctx context.Context, req *mcp.CallToolRequest, args *QueryIn) (*mcp.CallToolResult, *QueryOut, error) {
			isRead, err := IsReadQuery(args.Query)
			callToolResult := &mcp.CallToolResult{}
			if err != nil {
				callToolResult.SetError(err)
				logx.Errorf("failed to parse query: %v", err)
				return callToolResult, nil, fmt.Errorf("failed to parse query: %v", err)
			}
			if !isRead {
				callToolResult.SetError(fmt.Errorf("only read queries are allowed"))
				logx.Errorf("only read queries are allowed")
				return callToolResult, nil, fmt.Errorf("only read queries are allowed")
			}
			db, ok := svc.GetDB(args.Name)
			if !ok {
				callToolResult.SetError(fmt.Errorf("database connection %s not found", args.Name))
				logx.Errorf("database connection %s not found", args.Name)
				return callToolResult, nil, fmt.Errorf("database connection %s not found", args.Name)
			}
			rows, err := db.Raw(args.Query).Rows()
			if err != nil {
				callToolResult.SetError(fmt.Errorf("failed to execute query: %v", err))
				logx.Errorf("failed to execute query: %v", err)
				return callToolResult, nil, fmt.Errorf("failed to execute query: %v", err)
			}
			result, err := rowsToJSON(rows)
			if err != nil {
				callToolResult.SetError(fmt.Errorf("failed to convert rows to JSON: %v", err))
				logx.Errorf("failed to convert rows to JSON: %v", err)
				return callToolResult, nil, fmt.Errorf("failed to convert rows to JSON: %v", err)
			}
			callToolResult.UnmarshalJSON(result)
			return callToolResult, &QueryOut{Result: string(result)}, nil
		})
}

func IsReadQuery(query string) (bool, error) {
	parser, err := sqlparser.New(sqlparser.Options{})
	if err != nil {
		return false, err
	}

	statement, err := parser.Parse(query)
	if err != nil {
		return false, err
	}

	switch stmt := statement.(type) {
	case *sqlparser.Select:
		if stmt.Lock != sqlparser.NoLock || stmt.Into != nil {
			return false, nil
		}
		return true, nil
	case *sqlparser.Show, *sqlparser.ExplainTab, *sqlparser.ExplainStmt:
		return true, nil
	default:
		return false, nil
	}
}

func rowsToJSON(rows *sql.Rows) ([]byte, error) {
	defer rows.Close()

	cols, _ := rows.Columns()
	result := make([]map[string]any, 0)

	for rows.Next() {
		values := make([]any, len(cols))
		pointers := make([]any, len(cols))
		for i := range pointers {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}

		row := make(map[string]any)
		for i, col := range cols {
			switch v := values[i].(type) {
			case []byte:
				row[col] = string(v)
			default:
				row[col] = v
			}
		}
		result = append(result, row)
	}

	data, err := json.Marshal(result)
	return data, err
}
