package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/terminal"
)

const schema = capture.SchemaVersion
const maxLine = 64 << 20
const maxPack = int64(2 << 30)
const defaultFetchConnectTimeout = 3 * time.Minute
const maxFetchConnectTimeout = 15 * time.Minute
const childConnectGrace = time.Minute
const oneBlockAutomaticTransferPath = "Automatic transfer"
const oneBlockAutomaticTransferWait = "60s"

var (
	releasedProducerVersion = regexp.MustCompile(`(?:bedrock-engineering-suite|bedrock-debug-proxy)\s+(\d+)\.(\d+)\.(\d+)`)
	stampedDevProducer      = regexp.MustCompile(`^(?:bedrock-engineering-suite|bedrock-debug-proxy) dev \([0-9a-f]{40}\) - Bedrock [^ ]+ protocol [0-9]+$`)
)

type blobRef = capture.BlobRef
type packMeta struct {
	Name      string `json:"name"`
	UUID      string `json:"uuid"`
	Version   string `json:"version"`
	Encrypted bool   `json:"encrypted"`
}
type pack struct {
	Sequence uint64
	Hop      int
	Meta     packMeta
	Original blobRef
}
type manifestPart struct {
	Path string
	Blob blobRef
}
type derived struct {
	Archive   blobRef
	Manifests []manifestPart
}
type captureInfo struct {
	ID, StartedAt, GeneratorName, GeneratorVersion, GeneratorCommit string
	TargetName, TargetSelector, Status, BlobRoot                    string
}
type result struct {
	Name, UUID, Version string
	Hop                 int
	Encrypted           bool
	Hash, Directory     string
	Contents            []string
	Keys                int
	Sequence            uint64
}
type listFlag []string

var experienceDownloadOrder = []string{
	"The Hive",
	"CubeCraft",
	"MegaSMP",
	"Mineville Zeqa",
	"GALAXITE",
	"Lifeboat",
	"OneBlockOnline",
	"Treasure Hunt",
	"Dimension Clash",
	"GenWars",
	"SoulSteel",
	"Mob Maze",
	"Rob a Mob",
	"Enchanted [Skyblock]",
}

func (f *listFlag) String() string     { return strings.Join(*f, ",") }
func (f *listFlag) Set(v string) error { *f = append(*f, v); return nil }

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		terminal.Log(os.Stderr, "ERROR", "%v", err)
		if len(os.Args) > 1 && (os.Args[1] == "fetch" || os.Args[1] == "archive") {
			terminal.Log(os.Stderr, "HELP", "Run bedrock-pack-archive help %s", os.Args[1])
		} else {
			terminal.Log(os.Stderr, "HELP", "Run bedrock-pack-archive help")
		}
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	switch args[0] {
	case "fetch":
		return fetch(args[1:])
	case "archive":
		return archiveCapture(args[1:])
	case "help", "-h", "--help":
		if len(args) > 2 {
			return errors.New("help accepts at most one command")
		}
		for _, name := range args[1:] {
			switch name {
			case "fetch":
				return fetch([]string{"-h"})
			case "archive":
				return archiveCapture([]string{"-h"})
			default:
				return fmt.Errorf("unknown command %q", name)
			}
		}
		archiveUsage(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
func usage() {
	archiveUsage(os.Stderr)
}

func archiveUsage(w io.Writer) {
	c := terminal.New(w)
	c.Title("BedrockPackArchive", "Collect and organize Minecraft Bedrock resource packs.")
	c.Usage("bedrock-pack-archive COMMAND [options]")
	c.Section("Commands")
	c.Row("fetch", "Capture and archive one or more Experience targets in the standard order.")
	c.Row("archive", "Import a closed capture using the built-in verifier or an external producer.")
	c.Row("help [COMMAND]", "Show usage and options.")
	c.Section("Examples")
	c.Text("bedrock-pack-archive help fetch")
	c.Text("bedrock-pack-archive archive --capture DIR --output DIR")
	c.Section("Capture policy")
	c.Text("Keep captures by default. Use --keep-captures=false to discard successful temporary sessions. Failed captures are retained.")
	c.Text("Set --connect-timeout per upstream login and pack exchange. The default is 3m and the maximum is 15m.")
	c.Section("Experience routes")
	c.Text("Enchanted follows game menus. Mineville Zeqa discovers current form routes.")
	c.Text("Dimension Clash follows its reviewed 3vs3 forms after account tutorial completion.")
}

func archiveOptions(fs *flag.FlagSet, args []string) error {
	err := terminal.Parse(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		c := terminal.New(os.Stdout)
		if fs.Name() == "fetch" {
			c.Usage("bedrock-pack-archive fetch --bedrock-engineering-suite PATH --output DIR --target SELECTOR [options]")
			c.Text(`Repeat --target for multiple servers. Quote names with spaces, for example --target "experience:The Hive".`)
		} else {
			c.Usage("bedrock-pack-archive archive --capture DIR --output DIR [options]")
			c.Text("Read a closed local capture. Keep the archive private.")
		}
		c.Options(fs)
	}
	return err
}

func archiveLog(label, format string, args ...any) {
	terminal.Log(os.Stdout, label, format, args...)
}

func fetch(args []string) error {
	fs := flag.NewFlagSet("fetch", flag.ContinueOnError)
	bdp := fs.String("bedrock-engineering-suite", "", "`path` to the Bedrock Engineering Suite executable")
	output := fs.String("output", "", "write the archive to `DIR`")
	keep := fs.Bool("keep-captures", true, "retain successful temporary captures (failures are always kept)")
	connectTimeout := fs.Duration("connect-timeout", defaultFetchConnectTimeout, "per-hop upstream login and resource-pack exchange deadline (maximum 15m)")
	var targets listFlag
	fs.Var(&targets, "target", "experience:NAME `selector` (repeatable)")
	if err := archiveOptions(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *bdp == "" || *output == "" || len(targets) == 0 {
		return errors.New("fetch requires --bedrock-engineering-suite, --output, and --target")
	}
	if err := validateFetchConnectTimeout(*connectTimeout); err != nil {
		return err
	}
	for _, target := range targets {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(target)), "experience:") || experienceSelectorName(target) == "" {
			return fmt.Errorf("target %q must use an experience selector", target)
		}
	}
	orderedTargets, err := orderTargets(targets)
	if err != nil {
		return err
	}
	if err := checkVersion(*bdp); err != nil {
		return err
	}
	var failures []string
	for index, target := range orderedTargets {
		archiveLog("FETCH", "Target %d of %d  |  %s", index+1, len(orderedTargets), target)
		temp, err := os.MkdirTemp("", "bedrock-pack-archive-")
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: create temporary capture root: %v", target, err))
			continue
		}
		var packs []result
		if isEnchantedTarget(target) {
			packs, err = fetchEnchanted(*bdp, temp, *output, target, *connectTimeout)
		} else if isMinevilleTarget(target) {
			packs, err = fetchMineville(*bdp, temp, *output, *connectTimeout)
		} else if isDimensionTarget(target) {
			packs, err = fetchDimension(*bdp, temp, *output, *connectTimeout)
		} else if isCubeCraftTarget(target) || isOneBlockOnlineTarget(target) {
			navigationPath := ""
			if isOneBlockOnlineTarget(target) {
				navigationPath = oneBlockAutomaticTransferPath
			}
			packs, err = fetchSpawnedGolemSession(*bdp, temp, *output, target, *connectTimeout, navigationPath)
		} else {
			// #nosec G204 -- the operator selects the producer executable. Selectors are separate arguments.
			cmd := exec.CommandContext(context.Background(), *bdp, "run", "--upstream", target, "--auth", "device", "--packs-only", "--decrypt-resource-packs", "--connect-timeout", connectTimeout.String(), "--capture-root", temp)
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
			if runErr := cmd.Run(); runErr != nil {
				err = fmt.Errorf("bedrock engineering suite run failed: %w", runErr)
			} else {
				var captures []string
				captures, err = filepath.Glob(filepath.Join(temp, "session-*"))
				if err == nil && len(captures) != 1 {
					err = fmt.Errorf("expected one generated capture, found %d", len(captures))
				}
				if err == nil {
					packs, err = importCapture(*bdp, captures[0], *output)
				}
			}
		}
		if err != nil {
			terminal.Log(os.Stderr, "CAPTURE", "Retained at %s", temp)
			failures = append(failures, fmt.Sprintf("%s: %v", target, err))
			for _, p := range packs {
				printPackResult(p)
			}
			continue
		}
		for _, p := range packs {
			printPackResult(p)
		}
		if *keep {
			archiveLog("CAPTURE", "Retained at %s", temp)
		} else if err := removeTemp(temp); err != nil {
			failures = append(failures, fmt.Sprintf("%s: remove temporary capture: %v", target, err))
		}
	}
	if len(failures) != 0 {
		for _, failure := range failures {
			terminal.Log(os.Stderr, "ERROR", "%s", failure)
		}
		return fmt.Errorf("fetch incomplete. Failures %d across %d targets", len(failures), len(orderedTargets))
	}
	archiveLog("OK", "All targets completed  |  Targets %d", len(orderedTargets))
	return nil
}

func isCubeCraftTarget(target string) bool {
	return experienceSelectorName(target) == "cubecraft"
}

func isOneBlockOnlineTarget(target string) bool {
	return experienceSelectorName(target) == "oneblockonline"
}

func experienceSelectorName(target string) string {
	selector := strings.TrimSpace(target)
	if len(selector) >= len("experience:") && strings.EqualFold(selector[:len("experience:")], "experience:") {
		selector = selector[len("experience:"):]
	}
	return strings.ToLower(strings.Join(strings.Fields(selector), " "))
}

func golemNetworkArgs(target, captureDir, inputPath string, connectTimeout time.Duration) []string {
	return []string{
		"golem", "network", "--server", target,
		"--auth", "device", "--follow-transfers", "--decrypt-resource-packs",
		"--connect-timeout", connectTimeout.String(), "--timeout", "90s",
		"--capture", captureDir, "--input", inputPath,
	}
}

func golemNetworkScenario(target string) []byte {
	if isOneBlockOnlineTarget(target) {
		return []byte("{\"op\":\"wait\",\"duration\":\"" + oneBlockAutomaticTransferWait + "\"}\n{\"op\":\"quit\"}\n")
	}
	return []byte("{\"op\":\"quit\"}\n")
}

func fetchSpawnedGolemSession(binary, tempRoot, output, target string, connectTimeout time.Duration, navigationPath string) ([]result, error) {
	captureDir := filepath.Join(tempRoot, "golem-network")
	inputPath := filepath.Join(tempRoot, "post-spawn-scenario.jsonl")
	if err := os.WriteFile(inputPath, golemNetworkScenario(target), 0o600); err != nil {
		return nil, fmt.Errorf("write post-spawn scenario: %w", err)
	}
	// #nosec G204 -- the operator selects the producer executable. Selectors are separate arguments.
	cmd := exec.CommandContext(context.Background(), binary, golemNetworkArgs(target, captureDir, inputPath, connectTimeout)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("bedrock engineering suite golem network failed: %w", err)
	}
	packs, err := importCaptureWithNavigation(binary, captureDir, output, navigationPath, false)
	if err != nil {
		return packs, err
	}
	if notice := oneBlockRouteCoverageNotice(navigationPath, packs); notice != "" {
		terminal.Log(os.Stderr, "WARN", "%s", notice)
	}
	return packs, nil
}

func oneBlockRouteCoverageNotice(navigationPath string, packs []result) string {
	if navigationPath != oneBlockAutomaticTransferPath || hasChildHopOffer(packs) {
		return ""
	}
	return "No child-hop pack archive was observed for OneBlockOnline during the 60-second post-spawn window. This fetch contains only offers observed on the initial hop. Keep any prior child-route history."
}

func hasChildHopOffer(packs []result) bool {
	for _, pack := range packs {
		if pack.Hop > 1 {
			return true
		}
	}
	return false
}

func validateFetchConnectTimeout(timeout time.Duration) error {
	if timeout <= 0 || timeout > maxFetchConnectTimeout {
		return fmt.Errorf("--connect-timeout must be positive and at most %s", maxFetchConnectTimeout)
	}
	return nil
}

func printPackResult(p result) {
	state := "plaintext pack"
	if p.Encrypted {
		state = fmt.Sprintf("decrypted (%d contents.json files, %d per-file keys)", len(p.Contents), p.Keys)
	}
	archiveLog("PACK", "%s  |  %s  |  %s", p.Name, p.UUID, state)
	archiveLog("SAVED", "%s", p.Directory)
}
func orderTargets(targets []string) ([]string, error) {
	canonical := make(map[string]string, len(experienceDownloadOrder))
	for _, name := range experienceDownloadOrder {
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		canonical[key] = name
	}
	selected := make(map[string]string, len(targets))
	var extras []string
	seen := make(map[string]bool, len(targets))
	for _, target := range targets {
		selector := strings.TrimSpace(target)
		name := strings.TrimSpace(selector[len("experience:"):])
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		canonicalKey := key
		if key == "enchanted" {
			canonicalKey = "enchanted [skyblock]"
		}
		if seen[canonicalKey] {
			return nil, fmt.Errorf("duplicate Experience target %q", target)
		}
		seen[canonicalKey] = true
		if known, ok := canonical[canonicalKey]; ok {
			selected[canonicalKey] = "experience:" + known
		} else {
			extras = append(extras, selector)
		}
	}
	ordered := make([]string, 0, len(targets))
	for _, name := range experienceDownloadOrder {
		key := strings.ToLower(strings.Join(strings.Fields(name), " "))
		if target, ok := selected[key]; ok {
			ordered = append(ordered, target)
		}
	}
	ordered = append(ordered, extras...)
	return ordered, nil
}
func archiveCapture(args []string) error {
	fs := flag.NewFlagSet("archive", flag.ContinueOnError)
	bdp := fs.String("bedrock-engineering-suite", "", "`path` to an external verifier (built-in by default)")
	capture := fs.String("capture", "", "read a closed capture from `DIR`")
	output := fs.String("output", "", "write the archive to `DIR`")
	if err := archiveOptions(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 0 || *capture == "" || *output == "" {
		return errors.New("archive requires --capture and --output")
	}
	if *bdp != "" {
		if err := checkVersion(*bdp); err != nil {
			return err
		}
	}
	packs, err := importCapture(*bdp, *capture, *output)
	if err != nil {
		return err
	}
	for _, p := range packs {
		printPackResult(p)
	}
	archiveLog("OK", "Archive complete  |  Packs %d", len(packs))
	return nil
}
func checkVersion(binary string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// #nosec G204 -- the operator selects the executable and the version argument is fixed.
	out, err := exec.CommandContext(ctx, binary, "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("read Bedrock Engineering Suite version: %w", err)
	}
	return checkVersionOutput(string(out))
}

func checkVersionOutput(output string) error {
	output = strings.TrimSpace(output)
	if stampedDevProducer.MatchString(output) {
		return nil
	}
	m := releasedProducerVersion.FindStringSubmatch(output)
	if len(m) != 4 {
		return fmt.Errorf("unrecognized Bedrock Engineering Suite version: %s", output)
	}
	minor, err := strconv.Atoi(m[2])
	if err != nil || strconv.Itoa(minor) != m[2] || m[1] != "0" || minor < 3 || minor > 10 {
		return fmt.Errorf("unsupported Bedrock Engineering Suite version %s. Use a release from 0.3.x through 0.10.x or a stamped development build", m[0])
	}
	return nil
}
func importCapture(binary, captureDir, outputRoot string) ([]result, error) {
	return importCaptureWithNavigation(binary, captureDir, outputRoot, "", false)
}

func importCaptureWithNavigation(binary, captureDir, outputRoot, navigationPath string, allowFailed bool) ([]result, error) {
	root, err := filepath.Abs(captureDir)
	if err != nil {
		return nil, err
	}
	if binary == "" {
		verification, err := capture.Verify(root)
		if err != nil {
			return nil, fmt.Errorf("capture verification failed: %w", err)
		}
		if len(verification.Issues) > 0 {
			return nil, fmt.Errorf("capture verification failed: %s", strings.Join(verification.Issues, ", "))
		}
	} else {
		// #nosec G204 G702 -- the operator selects the producer. The capture is a separate argument.
		if out, err := exec.CommandContext(context.Background(), binary, "verify", root).CombinedOutput(); err != nil {
			return nil, fmt.Errorf("capture verification failed: %w: %s", err, strings.TrimSpace(string(out)))
		}
	}
	info, packs, derivedByParent, err := readCapture(root)
	if err != nil {
		return nil, err
	}
	if info.Status != "closed" && !(allowFailed && info.Status == "failed") {
		return nil, fmt.Errorf("capture status %q is not closed", info.Status)
	}
	if !supportedProducerGenerator(info.GeneratorName) || info.GeneratorVersion == "" {
		return nil, errors.New("capture was not generated by a supported Bedrock Engineering Suite client")
	}
	if len(packs) == 0 {
		return nil, errors.New("capture has no resource_pack.archive events")
	}
	serverDir := filepath.Join(outputRoot, serverFolder(info.TargetName, info.TargetSelector))
	if err := os.MkdirAll(serverDir, 0o700); err != nil {
		return nil, err
	}
	usedFolderNames, existingByArchive, err := existingArchiveFolders(serverDir)
	if err != nil {
		return nil, err
	}
	results := make([]result, 0, len(packs))
	written := make(map[string]result, len(packs))
	for _, item := range packs {
		d := derivedByParent[item.Sequence]
		chosen := item.Original
		if d.Archive.Path != "" {
			chosen = d.Archive
		}
		if item.Meta.Encrypted && d.Archive.Path == "" {
			return results, fmt.Errorf("encrypted pack %s has no decrypted archive", item.Meta.UUID)
		}
		if item.Meta.Encrypted && len(d.Manifests) == 0 {
			return results, fmt.Errorf("encrypted pack %s has no contents.json", item.Meta.UUID)
		}
		archiveFile, err := resolveBlob(root, info.BlobRoot, chosen)
		if err != nil {
			return results, err
		}
		if err := verifyBlob(archiveFile, chosen); err != nil {
			return results, fmt.Errorf("pack %s: %w", item.Meta.UUID, err)
		}
		contents := make([][]byte, 0, len(d.Manifests))
		for _, part := range d.Manifests {
			file, err := resolveBlob(root, info.BlobRoot, part.Blob)
			if err != nil {
				return results, err
			}
			if part.Blob.Size > 16<<20 {
				return results, errors.New("contents.json exceeds 16 MiB")
			}
			if err := verifyBlob(file, part.Blob); err != nil {
				return results, fmt.Errorf("contents.json: %w", err)
			}
			b, err := os.ReadFile(file)
			if err != nil {
				return results, err
			}
			if !json.Valid(b) {
				return results, fmt.Errorf("contents manifest %s is invalid JSON", part.Path)
			}
			contents = append(contents, b)
		}
		displayName, err := archivePackName(archiveFile, item.Meta.Name)
		if err != nil {
			return results, fmt.Errorf("resolve pack %s display name: %w", item.Meta.UUID, err)
		}
		baseFolderName := packFolder(displayName)
		archiveKey := normalizedArchiveKey(item.Meta.Name, chosen.SHA256)
		if existingFolder, ok := existingByArchive[archiveKey]; ok {
			dir := filepath.Join(serverDir, existingFolder)
			if cached, ok := written[dir]; ok {
				cached.Name, cached.UUID, cached.Version = item.Meta.Name, item.Meta.UUID, item.Meta.Version
				cached.Hop, cached.Encrypted, cached.Sequence = item.Hop, item.Meta.Encrypted, item.Sequence
				results = append(results, cached)
				continue
			}
			contentsNames, keys, err := inspectContents(dir)
			if err != nil {
				return results, fmt.Errorf("inspect existing pack %s: %w", existingFolder, err)
			}
			cached := result{item.Meta.Name, item.Meta.UUID, item.Meta.Version, item.Hop, item.Meta.Encrypted, chosen.SHA256, dir, contentsNames, keys, item.Sequence}
			written[dir] = cached
			results = append(results, cached)
			continue
		}
		folderName := uniquePackFolder(baseFolderName, chosen.SHA256, usedFolderNames)
		dir := filepath.Join(serverDir, folderName)
		if existingHash, ok := usedFolderNames[folderName]; ok && existingHash == chosen.SHA256 {
			if _, err := os.Lstat(dir); err == nil {
				contentsNames, keys, inspectErr := inspectContents(dir)
				if inspectErr != nil {
					return results, fmt.Errorf("inspect existing pack %s: %w", folderName, inspectErr)
				}
				existingByArchive[archiveKey] = folderName
				cached := result{item.Meta.Name, item.Meta.UUID, item.Meta.Version, item.Hop, item.Meta.Encrypted, chosen.SHA256, dir, contentsNames, keys, item.Sequence}
				written[dir] = cached
				results = append(results, cached)
				continue
			}
		}
		if previous, ok := written[dir]; ok {
			if previous.Hash != chosen.SHA256 {
				return results, fmt.Errorf("pack folder hash collision: %s", dir)
			}
			previous.Name, previous.UUID, previous.Version = item.Meta.Name, item.Meta.UUID, item.Meta.Version
			previous.Hop, previous.Encrypted, previous.Sequence = item.Hop, item.Meta.Encrypted, item.Sequence
			results = append(results, previous)
			continue
		}
		if _, err := os.Lstat(dir); err == nil {
			return results, fmt.Errorf("output already exists: %s", dir)
		} else if !errors.Is(err, os.ErrNotExist) {
			return results, err
		}
		stage, err := os.MkdirTemp(serverDir, ".pack-stage-")
		if err != nil {
			return results, err
		}
		if _, err = extractZip(archiveFile, stage); err == nil {
			for i, part := range d.Manifests {
				if err = writeContents(stage, part.Path, contents[i]); err != nil {
					break
				}
			}
		}
		if err == nil && !hasManifest(stage) {
			err = errors.New("pack has no manifest.json")
		}
		contentsNames, keys := []string{}, 0
		if err == nil {
			contentsNames, keys, err = inspectContents(stage)
		}
		if err != nil {
			_ = os.RemoveAll(stage)
			return results, fmt.Errorf("reconstruct %s: %w", item.Meta.UUID, err)
		}
		if err := os.Rename(stage, dir); err != nil {
			_ = os.RemoveAll(stage)
			return results, err
		}
		written[dir] = result{item.Meta.Name, item.Meta.UUID, item.Meta.Version, item.Hop, item.Meta.Encrypted, chosen.SHA256, dir, contentsNames, keys, item.Sequence}
		existingByArchive[archiveKey] = folderName
		results = append(results, written[dir])
	}
	if err := appendIndex(serverDir, info, results, navigationPath); err != nil {
		return results, err
	}
	return results, nil
}

func supportedProducerGenerator(name string) bool {
	switch name {
	case "bedrock-engineering-suite", "bedrock-engineering-suite-golem", "bedrock-debug-proxy", "bedrock-debug-proxy-golem":
		return true
	default:
		return false
	}
}

func existingArchiveFolders(serverDir string) (map[string]string, map[string]string, error) {
	used := make(map[string]string)
	byArchive := make(map[string]string)
	indexPath := filepath.Join(serverDir, "archive-index.jsonl")
	f, err := os.Open(indexPath)
	if errors.Is(err, os.ErrNotExist) {
		return used, byArchive, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64<<10), maxLine)
	for scanner.Scan() {
		var row struct {
			PackName        string `json:"pack_name"`
			ArchiveSHA256   string `json:"archive_sha256"`
			OutputDirectory string `json:"output_directory"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, nil, fmt.Errorf("decode existing archive index: %w", err)
		}
		folder := row.OutputDirectory
		if folder == "" || filepath.Base(folder) != folder || folder == "." || folder == ".." {
			return nil, nil, fmt.Errorf("invalid output directory in %s", indexPath)
		}
		if previous, ok := used[folder]; ok && previous != row.ArchiveSHA256 {
			return nil, nil, fmt.Errorf("archive index maps folder %s to multiple hashes", folder)
		}
		used[folder] = row.ArchiveSHA256
		if row.PackName != "" && row.ArchiveSHA256 != "" {
			key := normalizedArchiveKey(row.PackName, row.ArchiveSHA256)
			if _, ok := byArchive[key]; !ok {
				byArchive[key] = folder
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("read existing archive index: %w", err)
	}
	return used, byArchive, nil
}

func normalizedArchiveKey(name, digest string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " ")) + "\x00" + strings.ToLower(digest)
}
func readCapture(root string) (captureInfo, []pack, map[uint64]derived, error) {
	var info captureInfo
	cursor, err := capture.OpenCursor(root)
	if err != nil {
		return info, nil, nil, err
	}
	defer func() { _ = cursor.Close() }()
	var packs []pack
	derivedByParent := map[uint64]derived{}
	var problem error
	manifest, _, err := cursor.Scan(context.Background(), 0, func(event capture.Event) bool {
		switch event.Kind {
		case "resource_pack.archive", "resource_pack.decrypted_archive", "resource_pack.contents_manifest":
		default:
			return true
		}
		if event.Blob == nil {
			problem = fmt.Errorf("pack event %d has no blob", event.Sequence)
			return false
		}
		if event.Kind == "resource_pack.archive" {
			var meta packMeta
			if problem = json.Unmarshal(event.Data, &meta); problem != nil {
				return false
			}
			packs = append(packs, pack{event.Sequence, event.Hop, meta, *event.Blob})
			return true
		}
		if event.ParentSequence == nil || *event.ParentSequence == 0 {
			problem = errors.New("derived pack event has no parent sequence")
			return false
		}
		parent := *event.ParentSequence
		d := derivedByParent[parent]
		if event.Kind == "resource_pack.decrypted_archive" {
			d.Archive = *event.Blob
		} else {
			var data struct {
				Path string `json:"path"`
			}
			if problem = json.Unmarshal(event.Data, &data); problem != nil {
				return false
			}
			d.Manifests = append(d.Manifests, manifestPart{data.Path, *event.Blob})
		}
		derivedByParent[parent] = d
		return true
	})
	if err != nil || problem != nil {
		return info, nil, nil, errors.Join(err, problem)
	}
	if manifest.Schema != schema {
		return info, nil, nil, fmt.Errorf("unsupported capture schema %q", manifest.Schema)
	}
	info = captureInfo{ID: manifest.CaptureID, StartedAt: manifest.StartedAt, Status: manifest.Status, BlobRoot: manifest.BlobRoot,
		GeneratorName: manifest.Generator.Name, GeneratorVersion: manifest.Generator.Version, GeneratorCommit: manifest.Generator.Commit,
		TargetName: manifest.Options.Values["upstream_name"], TargetSelector: manifest.Options.Values["upstream_selector"]}
	return info, packs, derivedByParent, nil
}
func resolveBlob(root, blobRoot string, b blobRef) (string, error) {
	rel := filepath.Clean(filepath.FromSlash(b.Path))
	if filepath.IsAbs(rel) || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", errors.New("blob path escapes capture")
	}
	if !strings.HasPrefix(filepath.ToSlash(rel), strings.TrimSuffix(blobRoot, "/")+"/") {
		return "", errors.New("blob is outside declared blob root")
	}
	return capturePath(root, rel)
}
func capturePath(root, rel string) (string, error) {
	if filepath.IsAbs(rel) {
		return "", errors.New("absolute capture path rejected")
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	full := filepath.Join(base, filepath.Clean(filepath.FromSlash(rel)))
	back, err := filepath.Rel(base, full)
	if err != nil || back == ".." || strings.HasPrefix(back, ".."+string(os.PathSeparator)) {
		return "", errors.New("path escapes capture")
	}
	return full, nil
}
func verifyBlob(file string, b blobRef) error {
	stat, err := os.Stat(file)
	if err != nil {
		return err
	}
	if !stat.Mode().IsRegular() || stat.Size() != b.Size || stat.Size() > maxPack {
		return errors.New("blob size or type mismatch")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(b.SHA256) {
		return errors.New("blob checksum mismatch")
	}
	return nil
}
func extractZip(file, destination string) (int, error) {
	f, err := os.Open(file)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	z, err := zip.NewReader(f, st.Size())
	if err != nil {
		return 0, err
	}
	if len(z.File) > 100_000 {
		return 0, errors.New("too many ZIP entries")
	}
	seen := map[string]bool{}
	var total int64
	count := 0
	for _, entry := range z.File {
		name, err := safeZipName(entry.Name)
		if err != nil {
			return count, err
		}
		if seen[name] {
			return count, fmt.Errorf("duplicate ZIP path %s", name)
		}
		seen[name] = true
		target := filepath.Join(destination, filepath.FromSlash(name))
		rel, err := filepath.Rel(destination, target)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return count, errors.New("ZIP entry escaped output directory")
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return count, fmt.Errorf("symlink entry rejected: %s", name)
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return count, err
			}
			continue
		}
		if entry.UncompressedSize64 > uint64(maxPack-total) {
			return count, errors.New("ZIP exceeds 2 GiB expanded limit")
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return count, err
		}
		src, err := entry.Open()
		if err != nil {
			return count, err
		}
		dst, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			_ = src.Close()
			return count, err
		}
		n, copyErr := io.Copy(dst, io.LimitReader(src, maxPack-total+1))
		srcErr, dstErr := src.Close(), dst.Close()
		if copyErr != nil {
			return count, copyErr
		}
		if srcErr != nil {
			return count, srcErr
		}
		if dstErr != nil {
			return count, dstErr
		}
		if n < 0 || uint64(n) != entry.UncompressedSize64 {
			return count, fmt.Errorf("ZIP entry size mismatch: %s", name)
		}
		total += n
		count++
	}
	return count, nil
}
func safeZipName(value string) (string, error) {
	if value == "" || strings.ContainsRune(value, 0) || strings.Contains(value, "\\") || strings.Contains(value, ":") || path.IsAbs(value) {
		return "", fmt.Errorf("unsafe ZIP path %q", value)
	}
	for _, part := range strings.Split(value, "/") {
		if part == "." || part == ".." {
			return "", fmt.Errorf("non-canonical ZIP path %q", value)
		}
	}
	clean := path.Clean(value)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("ZIP path escapes root: %s", value)
	}
	return clean, nil
}
func writeContents(root, rel string, data []byte) error {
	name, err := safeZipName(rel)
	if err != nil {
		return err
	}
	if path.Base(name) != "contents.json" {
		return fmt.Errorf("not a contents.json path: %s", rel)
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	target := filepath.FromSlash(name)
	if old, err := dir.ReadFile(target); err == nil {
		if !bytes.Equal(old, data) {
			return fmt.Errorf("different contents.json already exists at %s", rel)
		}
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := dir.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return dir.WriteFile(target, data, 0o600)
}
func hasManifest(root string) bool {
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "manifest.json" {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
func countKeys(data []byte) int {
	var root map[string]json.RawMessage
	if json.Unmarshal(data, &root) != nil {
		return 0
	}
	var entries []map[string]json.RawMessage
	if json.Unmarshal(root["content"], &entries) != nil {
		return 0
	}
	n := 0
	for _, entry := range entries {
		if rawString(entry, "key") != "" {
			n++
		}
	}
	return n
}
func inspectContents(root string) ([]string, int, error) {
	paths := []string{}
	keys := 0
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = dir.Close() }()
	err = fs.WalkDir(dir.FS(), ".", func(file string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.EqualFold(entry.Name(), "contents.json") {
			return nil
		}
		data, err := dir.ReadFile(filepath.FromSlash(file))
		if err != nil {
			return err
		}
		paths = append(paths, file)
		keys += countKeys(data)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	sort.Strings(paths)
	return paths, keys, nil
}
func appendIndex(dir string, info captureInfo, packs []result, navigationPath string) (err error) {
	f, err := os.OpenFile(filepath.Join(dir, "archive-index.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	enc := json.NewEncoder(f)
	for _, p := range packs {
		row := map[string]any{
			"capture_id": info.ID, "captured_at": info.StartedAt, "generator_version": info.GeneratorVersion,
			"generator_commit": info.GeneratorCommit, "target_name": info.TargetName, "target_selector": info.TargetSelector,
			"hop": p.Hop, "pack_name": p.Name, "pack_uuid": p.UUID, "pack_version": p.Version,
			"source_sequence": p.Sequence, "archive_sha256": p.Hash, "output_directory": filepath.Base(p.Directory),
			"encrypted_at_source": p.Encrypted, "contents_json": p.Contents, "per_file_key_count": p.Keys,
		}
		if navigationPath != "" {
			row["navigation_path"] = navigationPath
		}
		if p.Hop == 1 {
			row["experience_path"] = "Hub"
		} else if navigationPath != "" {
			row["experience_path"] = navigationPath
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}
	return nil
}
func serverFolder(name, selector string) string {
	value := strings.TrimSpace(name)
	if value == "" {
		value = strings.TrimSpace(strings.TrimPrefix(selector, "experience:"))
	}
	switch strings.ToLower(value) {
	case "hive", "the hive":
		return "The-Hive"
	case "enchanted", "enchanted [skyblock]":
		return "Enchanted"
	default:
		return safeFolder(value)
	}
}
func packFolder(displayName string) string {
	name := safeFolder(displayName)
	if name == "" {
		name = "unnamed"
	}
	return name
}
func uniquePackFolder(name, digest string, used map[string]string) string {
	if previousDigest, ok := used[name]; !ok || previousDigest == digest {
		used[name] = digest
		return name
	}
	for suffix := 1; ; suffix++ {
		candidate := fmt.Sprintf("%s_%d", name, suffix)
		if previousDigest, ok := used[candidate]; !ok || previousDigest == digest {
			used[candidate] = digest
			return candidate
		}
	}
}
func archivePackName(archiveFile, sourceName string) (string, error) {
	if !strings.EqualFold(strings.TrimSpace(sourceName), "pack.name") {
		return sourceName, nil
	}
	archive, err := zip.OpenReader(archiveFile)
	if err != nil {
		return "", fmt.Errorf("open pack archive: %w", err)
	}
	defer func() { _ = archive.Close() }()
	for _, file := range archive.File {
		name := strings.TrimPrefix(strings.ReplaceAll(file.Name, "\\", "/"), "./")
		if !strings.EqualFold(name, "texts/en_US.lang") {
			continue
		}
		if file.UncompressedSize64 > uint64(maxPack) {
			return "", errors.New("texts/en_US.lang exceeds the 2 GiB expanded ZIP limit")
		}
		reader, err := file.Open()
		if err != nil {
			return "", fmt.Errorf("open texts/en_US.lang: %w", err)
		}
		// Stream the complete entry so large language files keep their display name
		// and ZIP checksum errors remain visible without buffering the whole file.
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 4096), 1<<20)
		var displayName string
		found := false
		for scanner.Scan() {
			if found {
				continue
			}
			line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\uFEFF"))
			key, value, ok := strings.Cut(line, "=")
			if !ok || strings.TrimSpace(key) != "pack.name" {
				continue
			}
			found = true
			if comment := strings.Index(value, "\t###"); comment >= 0 {
				value = value[:comment]
			}
			value = strings.TrimSpace(value)
			if value == "" || strings.EqualFold(value, "pack.name") {
				continue
			}
			displayName = value
		}
		closeErr := reader.Close()
		if err := scanner.Err(); err != nil {
			return "", fmt.Errorf("scan texts/en_US.lang with a 1 MiB line limit: %w", err)
		}
		if closeErr != nil {
			return "", fmt.Errorf("close texts/en_US.lang: %w", closeErr)
		}
		return displayName, nil
	}
	return "", nil
}
func safeFolder(value string) string {
	var b strings.Builder
	runes := []rune(value)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '§' && i+1 < len(runes) {
			i++
			continue
		}
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.', r == ' ', r >= 0x80:
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	result := strings.Trim(strings.TrimSpace(b.String()), ".")
	if len([]rune(result)) > 32 {
		result = string([]rune(result)[:32])
	}
	return strings.TrimRight(result, " .")
}
func removeTemp(dir string) error {
	base, err := filepath.Abs(os.TempDir())
	if err != nil {
		return err
	}
	full, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(base, full)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || !strings.HasPrefix(filepath.Base(full), "bedrock-pack-archive-") {
		return errors.New("refusing to remove outside this tool's temporary capture root")
	}
	return os.RemoveAll(full)
}
func rawString(m map[string]json.RawMessage, key string) string {
	var v string
	_ = json.Unmarshal(m[key], &v)
	return v
}
