package command

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/ui"

	"github.com/chzyer/readline"
)

func runSQLiteTerminal(ctx context.Context, app *app.App, dbPath string) (int, error) {
	title, subtitle := ui.REPLHeader(dbPath)
	ui.PrintMessage("%s", title)
	ui.PrintMessage("%s", subtitle)

	mainPrompt, continuationPrompt := ui.REPLPrompts()

	rl, err := readline.New(mainPrompt)
	if err != nil {
		return 1, fmt.Errorf("failed to init readline: %v", err)
	}
	defer rl.Close()

	var multiline strings.Builder
	for {
		line, err := rl.Readline()
		if err == io.EOF || errors.Is(err, readline.ErrInterrupt) {
			break
		}

		if err != nil {
			return 1, fmt.Errorf("failed to read line: %v", err)
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, ".") {
			if err := handleDotCommand(ctx, app, line); err != nil {
				return 1, fmt.Errorf("failed to handle dot command: %v", err)
			}
			continue
		}

		multiline.WriteString(line + " ")
		if !strings.HasSuffix(line, ";") {
			rl.SetPrompt(continuationPrompt)
			continue
		}

		query := strings.TrimSpace(multiline.String())
		multiline.Reset()
		rl.SetPrompt(mainPrompt)

		if err := executeQuery(ctx, app, query); err != nil {
			return 1, fmt.Errorf("failed to execute query: %v", err)
		}
	}

	return 0, nil
}

func handleDotCommand(ctx context.Context, app *app.App, cmd string) error {
	parts := strings.Fields(cmd)
	switch parts[0] {
	case ".exit", ".quit":
		ui.PrintMessage("Bye!")
		os.Exit(0)
	case ".help":
		handleHelpCommand()
	case ".tables":
		if err := handleTablesCommand(ctx, app); err != nil {
			return err
		}
	case ".schema":
		var filter string
		if len(parts) > 1 {
			filter = parts[1]
		}

		if err := handleSchemaCommand(ctx, app, filter); err != nil {
			return err
		}
	case ".indexes":
		var filter string
		if len(parts) > 1 {
			filter = parts[1]
		}
		if err := handleIndexesCommand(ctx, app, filter); err != nil {
			return err
		}

	case ".count":
		var tables []string
		if len(parts) > 1 {
			tables = append(tables, parts[1])
		}
		if err := handleCountCommand(ctx, app, tables); err != nil {
			return err
		}
	case ".dump":
		tableToDump := ""
		if len(parts) > 1 {
			tableToDump = parts[1]
		}
		if err := dumpData(ctx, app, tableToDump); err != nil {
			return err
		}
	default:
		ui.PrintError("Command %s not supported", parts[0])
	}

	return nil
}

func handleHelpCommand() {
	ui.PrintCommandReference(
		"SQLite REPL",
		"Dot commands control the REPL.",
		[]ui.HelpItem{
			{Name: ".help", Description: "Show this command reference"},
			{Name: ".tables", Description: "Print all tables"},
			{Name: ".schema [table]", Description: "Shows the CREATE TABLE command"},
			{Name: ".indexes [table]", Description: "List the indexes for a table"},
			{Name: ".dump [table]", Description: "Exports the data as INSERT INTO command"},
			{Name: ".count [table]", Description: "Prints the number rows in a table"},
			{Name: ".exit, .quit", Description: "Exit the REPL"},
		},
		[]string{
			"Multi-line SQL stays open until you finish the statement with ';'.",
			"Dot commands are handled by the REPL and do not require a trailing ';'.",
		},
	)
}

func handleTablesCommand(ctx context.Context, app *app.App) error {
	rows, err := app.DB.SQL.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return fmt.Errorf("failed listing tables: %v", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("failed scanning table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed reading tables: %v", err)
	}

	if len(names) == 0 {
		ui.PrintListPanel("Tables", nil, "No tables found.")
		return nil
	}

	ui.PrintListPanel("Tables", names, fmt.Sprintf("%d table(s)", len(names)))
	return nil
}

func handleSchemaCommand(ctx context.Context, app *app.App, filter string) error {
	query := "SELECT sql FROM sqlite_master WHERE type IN ('table','index','view') AND sql IS NOT NULL"
	if filter != "" {
		query += fmt.Sprintf(" AND name = '%s'", filter)
	}

	query = fmt.Sprintf("%s ORDER BY type, name", query)
	rows, _ := app.DB.SQL.QueryContext(ctx, query)
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return fmt.Errorf("failed scanning table: %v", err)
		}
		ui.PrintMessage("%s", strings.TrimSpace(s)+";")
	}

	return nil
}

func handleIndexesCommand(ctx context.Context, app *app.App, filter string) error {
	query := "SELECT name, tbl_name FROM sqlite_master WHERE type = 'index'"
	if filter != "" {
		query += fmt.Sprintf(" AND tbl_name = '%s'", filter)
	}
	rows, _ := app.DB.SQL.QueryContext(ctx, query)
	defer rows.Close()

	data := make([][]string, 0)
	for rows.Next() {
		var name, table string
		if err := rows.Scan(&name, &table); err != nil {
			return fmt.Errorf("failed scanning index: %v", err)
		}
		data = append(data, []string{name, table})
	}

	ui.PrintTablePanel("Indexes", []string{"Name", "Table"}, data, fmt.Sprintf("%d index(es)", len(data)))
	return nil
}

func handleCountCommand(ctx context.Context, app *app.App, tables []string) error {
	if len(tables) == 0 {
		rows, _ := app.DB.SQL.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
		defer rows.Close()
		for rows.Next() {
			var t string
			err := rows.Scan(&t)
			if err != nil {
				return fmt.Errorf("failed scanning table: %v", err)
			}
			tables = append(tables, t)
		}
	}

	data := make([][]string, 0, len(tables))
	for _, table := range tables {
		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM \"%s\"", table)
		rows, err := app.DB.SQL.QueryContext(ctx, query)
		if err != nil {
			return err
		}
		for rows.Next() {
			if err := rows.Scan(&count); err != nil {
				return fmt.Errorf("failed scanning table: %v", err)
			}
		}
		rows.Close()
		data = append(data, []string{table, fmt.Sprintf("%d", count)})
	}

	ui.PrintTablePanel("Row Counts", []string{"Table", "Rows"}, data, fmt.Sprintf("%d table(s)", len(data)))
	return nil
}

func dumpData(ctx context.Context, app *app.App, filterTable string) error {
	var tables []string
	if filterTable != "" {
		tables = append(tables, filterTable)
	} else {
		rows, _ := app.DB.SQL.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
		defer rows.Close()
		for rows.Next() {
			var t string
			err := rows.Scan(&t)
			if err != nil {
				return fmt.Errorf("failed scanning table: %v", err)
			}
			tables = append(tables, t)
		}
	}

	for _, table := range tables {
		query := fmt.Sprintf("SELECT * FROM \"%s\"", table)
		rows, err := app.DB.SQL.QueryContext(ctx, query)
		if err != nil {
			return fmt.Errorf("failed dumping table: %v", err)
		}

		cols, _ := rows.Columns()
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		for rows.Next() {
			err := rows.Scan(ptrs...)
			if err != nil {
				return fmt.Errorf("failed scanning table: %v", err)
			}
			strs := make([]string, len(cols))
			for i, v := range vals {
				if v == nil {
					strs[i] = "NULL"
				} else {
					strs[i] = fmt.Sprintf("'%v'", v)
				}
			}
			fmt.Printf("INSERT INTO \"%s\" VALUES (%s);\n", table, strings.Join(strs, ", "))
		}
		rows.Close()
	}

	return nil
}

func executeQuery(ctx context.Context, app *app.App, query string) error {
	upper := strings.ToUpper(strings.TrimSpace(query))
	if strings.HasPrefix(upper, "INSERT") ||
		strings.HasPrefix(upper, "UPDATE") ||
		strings.HasPrefix(upper, "DELETE") ||
		strings.HasPrefix(upper, "CREATE") ||
		strings.HasPrefix(upper, "DROP") ||
		strings.HasPrefix(upper, "ALTER") {
		result, err := app.DB.SQL.ExecContext(ctx, query)
		if err != nil {
			return fmt.Errorf("failed executing query: %v", err)
		}
		affected, _ := result.RowsAffected()
		ui.PrintMessage("OK (%d affected rows)", affected)
		return nil
	}

	rows, err := app.DB.SQL.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed executing query: %v", err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()

	count := 0
	vals := make([]interface{}, len(cols))
	ptrs := make([]interface{}, len(cols))
	data := make([][]string, 0)
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf("failed scanning row: %v", err)
		}
		strs := make([]string, len(cols))
		for i, v := range vals {
			if v == nil {
				strs[i] = "NULL"
			} else {
				strs[i] = fmt.Sprintf("%v", v)
			}
		}
		data = append(data, strs)
		count++
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed iterating rows: %v", err)
	}

	ui.PrintTablePanel("Query Result", cols, data, fmt.Sprintf("%d row(s)", count))
	return nil
}
