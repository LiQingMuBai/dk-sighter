// Command dbdump exports one MySQL database as a portable SQL script.
//
// It is a small stand-in for mysqldump: it walks the base tables of the target
// database, writes DROP TABLE + CREATE TABLE from SHOW CREATE TABLE and then
// streams every row back as batched multi-row INSERT statements.
//
//	go run . -host 127.0.0.1 -port 3306 -user root -password secret -db mydb -out dump.sql
//
// Import the result with:
//
//	mysql -h HOST -u USER -p TARGET_DB < dump.sql
//
// Values are emitted as quoted literals, which round-trips every column type
// this project uses. A BLOB/BINARY column would need a hex literal instead.
package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

const (
	// maxStatementBytes caps one INSERT. It stays far below the default
	// max_allowed_packet while keeping the number of statements low.
	maxStatementBytes = 4 << 20
	// dialTimeout bounds the initial connection attempt.
	dialTimeout = 15 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "dbdump:", err)
		os.Exit(1)
	}
}

// options carries the command line switches of the tool.
type options struct {
	host       string
	port       int
	user       string
	password   string
	database   string
	out        string
	tables     string
	schemaOnly bool
	dataOnly   bool
}

func run() error {
	var opt options
	flag.StringVar(&opt.host, "host", "43.199.94.88", "MySQL host or IP")
	flag.IntVar(&opt.port, "port", 3306, "MySQL port")
	flag.StringVar(&opt.user, "user", "jinke", "MySQL user")
	flag.StringVar(&opt.password, "password", "rCc433z3mBrC2w82", "MySQL password")
	flag.StringVar(&opt.database, "db", "jinke", "database to export (required)")
	flag.StringVar(&opt.out, "out", "dump.sql", "output file, stdout when empty")
	flag.StringVar(&opt.tables, "tables", "", "comma separated table subset, all tables when empty")
	flag.BoolVar(&opt.schemaOnly, "schema-only", false, "export the structure without any row")
	flag.BoolVar(&opt.dataOnly, "data-only", false, "export the rows without DROP/CREATE statements")
	flag.Parse()

	if opt.database == "" {
		return errors.New("-db is required")
	}
	if opt.schemaOnly && opt.dataOnly {
		return errors.New("-schema-only and -data-only are mutually exclusive")
	}

	db, err := open(opt)
	if err != nil {
		return err
	}
	defer db.Close()

	tables, err := listTables(db, opt)
	if err != nil {
		return err
	}
	if len(tables) == 0 {
		return fmt.Errorf("database %s has no table to export", opt.database)
	}

	out, closeOut, err := openOutput(opt.out)
	if err != nil {
		return err
	}
	defer closeOut()

	start := time.Now()
	w := bufio.NewWriterSize(out, 1<<20)
	if err := writeHeader(w, opt.database, len(tables)); err != nil {
		return err
	}
	for _, table := range tables {
		if !opt.dataOnly {
			if err := writeSchema(w, db, table); err != nil {
				return err
			}
		}
		if opt.schemaOnly {
			continue
		}
		rows, err := writeRows(w, db, table)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "%-32s %8d rows\n", table, rows)
	}
	if err := writeFooter(w); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "exported %d tables from %s in %s\n",
		len(tables), opt.database, time.Since(start).Round(time.Millisecond))
	return nil
}

// open dials the server and verifies the credentials before anything is read.
func open(opt options) (*sql.DB, error) {
	dsn := mysql.NewConfig()
	dsn.Net = "tcp"
	dsn.Addr = fmt.Sprintf("%s:%d", opt.host, opt.port)
	dsn.User = opt.user
	dsn.Passwd = opt.password
	dsn.DBName = opt.database
	dsn.Timeout = dialTimeout
	dsn.Params = map[string]string{"charset": "utf8mb4"}

	db, err := sql.Open("mysql", dsn.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", opt.database, err)
	}
	if err := db.PingContext(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect %s@%s:%d: %w", opt.user, opt.host, opt.port, err)
	}
	return db, nil
}

// listTables returns the base tables to export, honouring -tables.
func listTables(db *sql.DB, opt options) ([]string, error) {
	rows, err := db.Query(
		`SELECT table_name FROM information_schema.tables
		 WHERE table_schema = ? AND table_type = 'BASE TABLE'
		 ORDER BY table_name`, opt.database)
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	defer rows.Close()

	var all []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan table name: %w", err)
		}
		all = append(all, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	if strings.TrimSpace(opt.tables) == "" {
		return all, nil
	}

	// Keep the database order but drop every table the caller did not ask for,
	// so a typo in -tables fails loudly instead of silently exporting less.
	wanted := make(map[string]bool)
	for _, name := range strings.Split(opt.tables, ",") {
		if name = strings.TrimSpace(name); name != "" {
			wanted[name] = true
		}
	}
	var selected []string
	for _, name := range all {
		if wanted[name] {
			selected = append(selected, name)
			delete(wanted, name)
		}
	}
	if len(wanted) > 0 {
		unknown := make([]string, 0, len(wanted))
		for name := range wanted {
			unknown = append(unknown, name)
		}
		sort.Strings(unknown)
		return nil, fmt.Errorf("unknown table(s): %s", strings.Join(unknown, ", "))
	}
	return selected, nil
}

// openOutput resolves -out, falling back to stdout.
func openOutput(path string) (io.Writer, func(), error) {
	if path == "" {
		return os.Stdout, func() {}, nil
	}
	file, err := os.Create(path)
	if err != nil {
		return nil, nil, fmt.Errorf("create %s: %w", path, err)
	}
	return file, func() { file.Close() }, nil
}

func writeHeader(w *bufio.Writer, database string, tables int) error {
	_, err := fmt.Fprintf(w, `-- MySQL dump generated by dbdump
-- Database: %s
-- Tables: %d
-- Generated at: %s
--
-- Import with: mysql -h HOST -u USER -p TARGET_DB < this-file.sql

/*!40101 SET NAMES utf8mb4 */;
/*!40014 SET FOREIGN_KEY_CHECKS=0 */;
SET UNIQUE_CHECKS=0;

`, database, tables, time.Now().Format("2006-01-02 15:04:05"))
	return err
}

func writeFooter(w *bufio.Writer) error {
	_, err := fmt.Fprint(w, "\n/*!40014 SET FOREIGN_KEY_CHECKS=1 */;\nSET UNIQUE_CHECKS=1;\n-- dump finished\n")
	return err
}

// writeSchema emits the DROP/CREATE pair of one table.
func writeSchema(w *bufio.Writer, db *sql.DB, table string) error {
	var name, ddl string
	if err := db.QueryRow("SHOW CREATE TABLE "+quoteIdent(table)).Scan(&name, &ddl); err != nil {
		return fmt.Errorf("show create table %s: %w", table, err)
	}
	fmt.Fprintf(w, "\n--\n-- Table structure for %s\n--\n", quoteIdent(table))
	fmt.Fprintf(w, "DROP TABLE IF EXISTS %s;\n%s;\n", quoteIdent(table), ddl)
	return nil
}

// writeRows streams the content of one table and reports how many rows went out.
func writeRows(w *bufio.Writer, db *sql.DB, table string) (int, error) {
	rows, err := db.Query("SELECT * FROM " + quoteIdent(table))
	if err != nil {
		return 0, fmt.Errorf("select %s: %w", table, err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("columns of %s: %w", table, err)
	}
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteIdent(column)
	}
	prefix := fmt.Sprintf("INSERT INTO %s (%s) VALUES ", quoteIdent(table), strings.Join(quoted, ","))

	values := make([]any, len(columns))
	scan := make([]any, len(columns))
	for i := range values {
		scan[i] = &values[i]
	}

	fmt.Fprintf(w, "\n--\n-- Data for %s\n--\n", quoteIdent(table))

	var (
		statement strings.Builder
		tuple     strings.Builder
		count     int
	)
	for rows.Next() {
		if err := rows.Scan(scan...); err != nil {
			return count, fmt.Errorf("scan %s row %d: %w", table, count+1, err)
		}
		tuple.WriteByte('(')
		for i, value := range values {
			if i > 0 {
				tuple.WriteByte(',')
			}
			writeLiteral(&tuple, value)
		}
		tuple.WriteByte(')')

		if statement.Len() == 0 {
			statement.WriteString(prefix)
		} else {
			statement.WriteByte(',')
		}
		statement.WriteString(tuple.String())
		tuple.Reset()
		count++

		if statement.Len() >= maxStatementBytes {
			if err := flushStatement(w, &statement); err != nil {
				return count, err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return count, fmt.Errorf("read %s: %w", table, err)
	}
	return count, flushStatement(w, &statement)
}

// flushStatement terminates and writes the pending INSERT, if any.
func flushStatement(w *bufio.Writer, statement *strings.Builder) error {
	if statement.Len() == 0 {
		return nil
	}
	statement.WriteString(";\n")
	_, err := w.WriteString(statement.String())
	statement.Reset()
	return err
}

// writeLiteral renders one column value as a MySQL literal. Numeric and
// temporal values are quoted too, which MySQL accepts for every column type
// used here and which keeps the writing path single.
func writeLiteral(b *strings.Builder, value any) {
	switch v := value.(type) {
	case nil:
		b.WriteString("NULL")
	case []byte:
		writeQuoted(b, string(v))
	case string:
		writeQuoted(b, v)
	case bool:
		if v {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case float64:
		b.WriteString(strconv.FormatFloat(v, 'f', -1, 64))
	default:
		writeQuoted(b, fmt.Sprint(v))
	}
}

// writeQuoted escapes one string so MySQL reads it back byte for byte.
func writeQuoted(b *strings.Builder, s string) {
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case 0:
			b.WriteString(`\0`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '"':
			b.WriteString(`\"`)
		case 26:
			b.WriteString(`\Z`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('\'')
}

// quoteIdent wraps an identifier in backticks.
func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
