// Package admincli is the server's admin commands, run as "hugespaceship admin <command>": setting
// players' roles and making the API tokens they use with the web API
package admincli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const usage = `Usage: hugespaceship admin <command>

Commands:
  set-role <username> <player|admin>   Set a player's role. Admins can pick levels for Team Picks.
  create-token <username> <name>       Make an API token for the player, for the web API. It's shown once.
  revoke-tokens <username>             Delete every API token the player has.
`

// Run runs an admin command, writing what it did to out, and returns the exit code
func Run(pool *pgxpool.Pool, args []string, out io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return 2
	}
	conn, err := pool.Acquire(context.Background())
	if err != nil {
		fmt.Fprintln(out, "Failed to connect to the database:", err)
		return 1
	}
	defer conn.Release()

	err = run(conn, args, out)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprint(out, usage)
		return 2
	case errors.Is(err, pgx.ErrNoRows):
		fmt.Fprintln(out, "No player is called", args[1])
		return 1
	default:
		fmt.Fprintln(out, "Failed:", err)
		return 1
	}
}

var errUsage = errors.New("usage")

func run(conn *pgxpool.Conn, args []string, out io.Writer) error {
	switch {
	case args[0] == "set-role" && len(args) == 3:
		role := args[2]
		if role != db.RolePlayer && role != db.RoleAdmin {
			return errUsage
		}
		if err := db.SetRole(conn, args[1], role); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s is now %s\n", args[1], role)
	case args[0] == "create-token" && len(args) == 3:
		token, err := db.CreateToken(conn, args[1], args[2])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "API token %q for %s (shown only now):\n%s\n", args[2], args[1], token)
	case args[0] == "revoke-tokens" && len(args) == 2:
		n, err := db.RevokeTokens(conn, args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Deleted %d API tokens for %s\n", n, args[1])
	default:
		return errUsage
	}
	return nil
}
