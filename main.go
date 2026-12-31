// group_members lists the members of a group, sorted by username, along with
// their real names.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

const (
	defaultGroupFile = "/etc/group"
	passwdFile       = "/etc/passwd"
)

// groupMembers returns the sorted, de-duplicated members of the named group,
// read from data in /etc/group format (name:password:gid:member,member...).
func groupMembers(r io.Reader, group string) ([]string, error) {
	scanner := bufio.NewScanner(r)
	// Groups with many members can exceed the Scanner's default 64KB limit.
	scanner.Buffer(nil, 16*1024*1024)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), ":")
		if len(fields) < 4 || fields[0] != group {
			continue
		}
		var members []string
		for m := range strings.SplitSeq(fields[3], ",") {
			if m = strings.TrimSpace(m); m != "" {
				members = append(members, m)
			}
		}
		slices.Sort(members)
		return slices.Compact(members), nil
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("group %q not found", group)
}

// realNames maps usernames to real names, read from data in /etc/passwd format
// (name:password:uid:gid:comment:home:shell). The comment may hold additional
// comma-separated details, such as phone numbers; only the name is kept.
func realNames(r io.Reader) (map[string]string, error) {
	names := make(map[string]string)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), ":")
		if len(fields) < 5 {
			continue
		}
		name, _, _ := strings.Cut(fields[4], ",")
		names[fields[0]] = strings.TrimSpace(name)
	}
	return names, scanner.Err()
}

func run(groupFile, group string, out io.Writer) error {
	gf, err := os.Open(groupFile)
	if err != nil {
		return err
	}
	defer gf.Close()
	members, err := groupMembers(gf, group)
	if err != nil {
		return fmt.Errorf("%s: %w", groupFile, err)
	}

	pf, err := os.Open(passwdFile)
	if err != nil {
		return err
	}
	defer pf.Close()
	names, err := realNames(pf)
	if err != nil {
		return fmt.Errorf("%s: %w", passwdFile, err)
	}

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, m := range members {
		name, ok := names[m]
		switch {
		case !ok:
			name = "(not in " + passwdFile + ")"
		case name == "":
			name = "(no name)"
		}
		fmt.Fprintf(w, "%s\t%s\n", m, name)
	}
	return w.Flush()
}

func main() {
	groupFile := flag.String("groupfile", defaultGroupFile, "read group members from `file`")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [-groupfile file] <group>\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*groupFile, flag.Arg(0), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "group_members:", err)
		os.Exit(1)
	}
}
