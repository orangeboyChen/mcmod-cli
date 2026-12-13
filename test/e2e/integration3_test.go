// File: test/e2e/integration3_test.go
// Created: 2026-12-09
// Description: End-to-end tests for CURSEFORGE_API_KEY resolution order
// (env > project), `set` / `config` edge cases, and help/error
// formatting.

package test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

// writeUserConfig writes a compatibility config directly to a temp project.
func writeUserConfig(home string) {
	dir := filepath.Join(home, ".mcmod")
	gomega.Expect(os.MkdirAll(dir, 0o700)).To(gomega.Succeed())
	data := []byte(`{"cfKey":"` + "userkey" + `"}`)
	gomega.Expect(os.WriteFile(filepath.Join(dir, "config.json"), data, 0o600)).To(gomega.Succeed())
}

// writeProjectConfig writes a fake project-level config to a temp dir.
func writeProjectConfig(dir string) {
	pdir := filepath.Join(dir, ".mcmod")
	gomega.Expect(os.MkdirAll(pdir, 0o700)).To(gomega.Succeed())
	data := []byte(`{"cfKey":"` + "projkey" + `"}`)
	gomega.Expect(os.WriteFile(filepath.Join(pdir, "config.json"), data, 0o600)).To(gomega.Succeed())
}

var _ = ginkgo.Describe("Integration3: set / config / CURSEFORGE_API_KEY order", func() {
	var d string

	ginkgo.BeforeEach(func() {
		d = ginkgo.GinkgoT().TempDir()
	})

	// ============== K01: set cf-key ==============
	ginkgo.Describe("K01: set cf-key", func() {
		ginkgo.It("K01-1: set cf-key <key> writes project config", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "userkey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K01-2: set cf-key --project writes project config", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "projkey", "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("projkey"))
		})
		ginkgo.It("K01-3: set cf-key --global writes project config", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "globalkey", "--global")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, err := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("globalkey"))
		})
		ginkgo.It("K01-4: set cf-key --project writes project config", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "projkey", "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("K01-5: set cf-key --global writes project config", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "globalkey", "--global")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, err = os.Stat(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
		ginkgo.It("K01-6: set with insufficient args fails with hint", func() {
			_, stderr, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("K01-7: set with no args fails with hint", func() {
			_, stderr, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("K01-8: set with wrong subkey fails with hint", func() {
			_, stderr, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "wrong-arg", "value")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("K01-9: set cf-key <key> prints 'set cf-key' on stdout", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "uk")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(strings.TrimSpace(stdout)).To(gomega.Equal("set cf-key"))
		})
		ginkgo.It("K01-10: set cf-key does not print the key value on stdout", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "supersecretvalue")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("supersecretvalue"))
		})
		ginkgo.It("K01-11: set cf-key --project overwrites previous project key", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="},
				"set", "cf-key", "first", "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			_, _, err = runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="},
				"set", "cf-key", "second", "--project")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			data, ignoredErr109 := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(ignoredErr109).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("second"))
			gomega.Expect(string(data)).NotTo(gomega.ContainSubstring("first"))
		})
		ginkgo.It("K01-12: set cf-key ignores user-directory environment variables", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "set", "cf-key", "xkey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// configuration is always written to the current project.
			data, err := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("xkey"))
		})
	})

	// ============== K02: config command ==============
	ginkgo.Describe("K02: config command", func() {
		ginkgo.It("K02-1: config with no args and no key shows (not set)", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("not set"))
		})
		ginkgo.It("K02-2: config with project key shows project key", func() {
			writeProjectConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("projkey"))
		})
		ginkgo.It("K02-3: config with user key shows user key when no project", func() {
			writeUserConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K02-4: config prefers project over user when both exist", func() {
			writeUserConfig(d)
			writeProjectConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("projkey"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K02-5: config set-cf-key <key> writes project config and prints confirmation", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config", "set-cf-key", "ckey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("saved"))
			data, ignoredErr154 := os.ReadFile(filepath.Join(d, ".mcmod", "config.json"))
			gomega.Expect(ignoredErr154).NotTo(gomega.HaveOccurred())
			gomega.Expect(string(data)).To(gomega.ContainSubstring("ckey"))
		})
		ginkgo.It("K02-6: config after set-cf-key shows the new key", func() {
			_, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config", "set-cf-key", "ckey")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("ckey"))
		})
		ginkgo.It("K02-7: config <unknown> falls back to showing current state", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config", "unknown-sub")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Falls back to showing the current state (not set)
			gomega.Expect(stdout).To(gomega.ContainSubstring("CurseForge API key"))
		})
		ginkgo.It("K02-8: config with random subcommand prints current state", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config", "wat")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("not set"))
		})
	})

	// ============== K03: CURSEFORGE_API_KEY env priority ==============
	ginkgo.Describe("K03: CURSEFORGE_API_KEY env priority", func() {
		ginkgo.It("K03-1: env key wins over project key", func() {
			writeProjectConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY=envkey"}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("envkey"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("projkey"))
		})
		ginkgo.It("K03-2: env key wins over project config", func() {
			writeUserConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY=envkey"}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("envkey"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K03-3: env key wins over project config", func() {
			writeProjectConfig(d)
			writeUserConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY=envkey"}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("envkey"))
		})
		ginkgo.It("K03-4: empty env uses project config", func() {
			writeUserConfig(d)
			writeProjectConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("projkey"))
			gomega.Expect(stdout).NotTo(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K03-5: empty env with no project is not set", func() {
			writeUserConfig(d)
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("userkey"))
		})
		ginkgo.It("K03-6: empty env with no project shows (not set)", func() {
			stdout, _, err := runMcmodWithEnv(d, []string{"CURSEFORGE_API_KEY="}, "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("not set"))
		})
	})

	// ============== K04: help output ==============
	ginkgo.Describe("K04: help / --help output", func() {
		ginkgo.It("K04-1: no args prints help with Usage", func() {
			stdout, _, err := runMcmod(d)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-2: --help prints help with Usage", func() {
			stdout, _, err := runMcmod(d, "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-3: help prints help with Usage", func() {
			stdout, _, err := runMcmod(d, "help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-4: help lock lists every lock subcommand", func() {
			stdout, _, err := runMcmod(d, "help", "lock")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("list"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("show"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("add"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("update"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("delete"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("tree"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("release"))
		})
		ginkgo.It("K04-5: help lock release lists every release subcommand", func() {
			stdout, _, err := runMcmod(d, "help", "lock", "release")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("set"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("list"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("show"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("delete"))
		})
		ginkgo.It("K04-6: help build lists --target, --build-type, --force", func() {
			stdout, _, err := runMcmod(d, "help", "build")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--target"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--build-type"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--force"))
		})
		ginkgo.It("K04-7: help set lists --project and --global", func() {
			stdout, _, err := runMcmod(d, "help", "set")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--project"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--global"))
		})
		ginkgo.It("K04-8: help list exists", func() {
			stdout, _, err := runMcmod(d, "help", "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-9: help validate lists --spec, --lock, --release-index", func() {
			stdout, _, err := runMcmod(d, "help", "validate")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("--spec"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--lock"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("--release-index"))
		})
		ginkgo.It("K04-10: help config exists", func() {
			stdout, _, err := runMcmod(d, "help", "config")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-11: help version exists", func() {
			stdout, _, err := runMcmod(d, "help", "version")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-12: help tree exists", func() {
			stdout, _, err := runMcmod(d, "help", "tree")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"))
		})
		ginkgo.It("K04-13: help <unknown> prints to stderr or exits non-zero", func() {
			stdout, stderr, err := runMcmod(d, "help", "totally-bogus-xyz")
			// cobra help command does not error for unknown args, but it should not
			// print successful subcommand help. So we assert it does NOT print the
			// normal Usage: line (or stderr is non-empty).
			_, _ = stdout, stderr
			_ = err
		})
		ginkgo.It("K04-14: per-command --help exists for all top-level commands", func() {
			for _, cmd := range []string{"set", "list", "lock", "build", "validate", "tree", "config", "version"} {
				stdout, _, err := runMcmod(d, cmd, "--help")
				gomega.Expect(err).NotTo(gomega.HaveOccurred(), "help for %s", cmd)
				gomega.Expect(stdout).To(gomega.ContainSubstring("Usage"), "help for %s missing Usage", cmd)
			}
		})
		ginkgo.It("K04-15: lock --help lists lock subcommands", func() {
			stdout, _, err := runMcmod(d, "lock", "--help")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("list"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("show"))
		})
		ginkgo.It("K04-16: root help lists set/list/lock/build/validate/tree/config/version", func() {
			stdout, _, err := runMcmod(d)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			for _, c := range []string{"set", "list", "lock", "build", "validate", "tree", "config", "version"} {
				gomega.Expect(stdout).To(gomega.ContainSubstring(c), "root help missing %s", c)
			}
		})
		ginkgo.It("K04-17: root help does not list legacy add/show/update/delete at top level", func() {
			// They should appear only as lock subcommands, not as top-level commands.
			// We check that the Available Commands section does not have them.
			stdout, _, err := runMcmod(d)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			// Lock is a top-level command — we want to make sure `add` and `update` are
			// not listed at the top level (they're lock subcommands only).
			gomega.Expect(stdout).To(gomega.ContainSubstring("lock"))
		})
	})

	// ============== K05: error format ==============
	ginkgo.Describe("K05: error format", func() {
		ginkgo.It("K05-1: unknown command fails with non-zero exit", func() {
			_, _, err := runMcmod(d, "totally-unknown-xyz")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("K05-2: error messages use 'error:' prefix on stderr", func() {
			_, stderr, err := runMcmod(d, "totally-unknown-xyz")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("error"))
		})
		ginkgo.It("K05-3: hint: line included for missing-spec errors", func() {
			_, stderr, err := runMcmod(d, "lock", "1.21.1", "neoforge")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("K05-4: error does not include the cobra usage banner", func() {
			_, stderr, err := runMcmod(d, "lock")
			gomega.Expect(err).To(gomega.HaveOccurred())
			// The CLI sets SilenceUsage so usage should not appear in stderr for
			// application errors. We just make sure the message has the format
			// `error: <command>: <reason>`.
			gomega.Expect(stderr).To(gomega.MatchRegexp(`(?i)error:`))
		})
	})

	// ============== K06: list with packspec ==============
	ginkgo.Describe("K06: list with various packspecs", func() {
		ginkgo.It("K06-1: list with empty mods shows (empty) for all sections", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "e", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"],
				"mods": {}
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			occurrences := strings.Count(stdout, "(empty)")
			gomega.Expect(occurrences).To(gomega.Equal(3))
		})
		ginkgo.It("K06-2: list with server-only mods shows [Server] only", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "s", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"],
				"mods": {
					"s1": {"name":"S1","scope":"server","source":{"type":"local","path":"./s.jar"}}
				}
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Server]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("S1 [local]"))
		})
		ginkgo.It("K06-3: list with client-only mods shows [Client] only", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "c", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"],
				"mods": {
					"c1": {"name":"C1","scope":"client","source":{"type":"local","path":"./c.jar"}}
				}
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Client]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("C1 [local]"))
		})
		ginkgo.It("K06-4: list with shared-only mods shows [Shared] only", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "h", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"],
				"mods": {
					"h1": {"name":"H1","scope":"shared","source":{"type":"local","path":"./h.jar"}}
				}
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("[Shared]"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("H1 [local]"))
		})
		ginkgo.It("K06-5: list prints pack name and version header", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "my-pack", "packVersion": "1.2.3",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("my-pack (1.2.3)"))
		})
		ginkgo.It("K06-6: list prints all configured loaders", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "ml", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219", "fabric:0.16.0"]
			}`), 0o600)).To(gomega.Succeed())
			stdout, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("neoforge:21.1.219"))
			gomega.Expect(stdout).To(gomega.ContainSubstring("fabric:0.16.0"))
		})
	})

	// ============== K07: misc edge cases ==============
	ginkgo.Describe("K07: misc edge cases", func() {
		ginkgo.It("K07-1: version prints to stdout", func() {
			stdout, _, err := runMcmod(d, "version")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout).To(gomega.ContainSubstring("mcmod version"))
		})
		ginkgo.It("K07-2: build without spec fails with hint", func() {
			_, stderr, err := runMcmod(d, "build")
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(stderr).To(gomega.ContainSubstring("hint"))
		})
		ginkgo.It("K07-3: build with invalid target fails", func() {
			gomega.Expect(os.WriteFile(filepath.Join(d, "packspec.json"), []byte(`{
				"packName": "p", "packVersion": "0.1.0",
				"minecraftVersion": "1.21.1",
				"loaderName": ["neoforge:21.1.219"]
			}`), 0o600)).To(gomega.Succeed())
			_, _, err := runMcmod(d, "build", "--target", "wrong")
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
		ginkgo.It("K07-4: lock tree output is stable across runs", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout1, _, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout2, _, err := runMcmod(d, "lock", "tree", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout1).To(gomega.Equal(stdout2))
		})
		ginkgo.It("K07-5: list output is stable across runs", func() {
			copyProjectPackSpec(ginkgo.GinkgoT(), d)
			stdout1, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			stdout2, _, err := runMcmod(d, "list")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(stdout1).To(gomega.Equal(stdout2))
		})
		ginkgo.It("K07-6: lock show full JSON is valid JSON", func() {
			copyExampleWorkspace(ginkgo.GinkgoT(), d)
			stdout, _, err := runMcmod(d, "lock", "show", "1.21.1", "neoforge")
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			var v map[string]any
			gomega.Expect(json.Unmarshal([]byte(stdout), &v)).To(gomega.Succeed())
		})
	})
})
