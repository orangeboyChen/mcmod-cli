// File: internal/service/build_zip_cf.go
// Created: 2026-12-09
// Description: CurseForge modpack layout writer (manifest.json + modlist.html + overrides/).

package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/orangeboyChen/mcmod-cli/internal/domain"
)

// curseforgeManifest mirrors the on-disk JSON shape of a CurseForge modpack
// `manifest.json`. The fields are the documented subset that the official
// CurseForge app and third-party launchers consume. The struct uses
// snake_case JSON tags so the file matches the published schema byte for
// byte; do not rename fields without bumping the contract with downstream
// launchers.
type (
	curseforgeManifest struct {
		Minecraft       curseforgeMinecraft     `json:"minecraft"`
		ManifestType    string                  `json:"manifestType"`
		ManifestVersion int                     `json:"manifestVersion"`
		Name            string                  `json:"name"`
		Version         string                  `json:"version"`
		Author          string                  `json:"author,omitempty"`
		Files           []curseforgeManifestMod `json:"files"`
		Overrides       string                  `json:"overrides"`
	}

	curseforgeMinecraft struct {
		Version    string                  `json:"version"`
		ModLoaders []curseforgeModLoaderID `json:"modLoaders"`
	}

	curseforgeModLoaderID struct {
		ID      string `json:"id"`
		Primary bool   `json:"primary"`
	}

	curseforgeManifestMod struct {
		ProjectID int  `json:"projectID"`
		FileID    int  `json:"fileID"`
		Required  bool `json:"required"`
	}

	manifestModRef struct {
		Key       string
		Name      string
		Version   string
		ProjectID int
		FileID    int
	}
)

const noSkippedClientMods = 0

var errUnrepresentableClientMods = errors.New("client mod(s) cannot be represented in manifest")

// BuildArtifactCF builds a manifest-only CurseForge modpack zip. Client and
// shared mods must all have a CurseForge modId and fileId. Server mods are
// excluded. The artifact contains manifest.json, modlist.html, and optional
// config and resourcepack overrides, but never bundled mod jars.
func BuildArtifactCF(spec *domain.PackSpec, lock *domain.PackLock, mcVersion string, force bool) (artifactPath string, retErr error) {
	if spec == nil {
		return "", errSpecIsNil
	}
	if lock == nil {
		return "", errLockIsNil
	}
	if err := ValidateBuildLock(spec, lock, domain.ScopeClient); err != nil {
		return "", err
	}
	loader, loaderVer := loaderFromLock(lock)
	bc := &buildContext{
		Spec:          spec,
		Lock:          lock,
		McVersion:     mcVersion,
		Loader:        loader,
		LoaderVersion: loaderVer,
		RootDir:       ".",
	}
	out := bc.zipPath("cf")
	if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
		return "", err
	}
	if !force {
		if _, err := os.Stat(out); err == nil {
			return "", fmt.Errorf("%w%s (use --force to overwrite)", errArtifactAlreadyExistsAt, out)
		}
	}

	manifest, manifestMods, err := bc.prepareCurseForgeMods()
	if err != nil {
		return "", err
	}

	f, err := os.Create(out)
	if err != nil {
		return "", err
	}
	w := zip.NewWriter(f)
	defer func() {
		if closeErr := w.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("finish CurseForge zip: %w", closeErr))
		}
		if closeErr := f.Close(); closeErr != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close CurseForge zip: %w", closeErr))
		}
		if retErr != nil {
			artifactPath = ""
			if removeErr := os.Remove(out); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				retErr = errors.Join(retErr, fmt.Errorf("remove incomplete CurseForge zip: %w", removeErr))
			}
		}
	}()
	if err := bc.writeCurseForgeContents(w, manifest, manifestMods); err != nil {
		return "", err
	}
	return out, nil
}

func (bc *buildContext) writeCurseForgeContents(w *zip.Writer, manifest curseforgeManifest, manifestMods []manifestModRef) error {
	// manifest.json
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("build cf: marshal manifest: %w", err)
	}
	if err := writeZipEntry(w, "manifest.json", manifestJSON); err != nil {
		return err
	}

	sort.SliceStable(manifestMods, func(i, j int) bool {
		return manifestMods[i].Key < manifestMods[j].Key
	})

	// modlist.html
	modlistHTML := renderCurseForgeModlistHTML(manifest, manifestMods)
	if err := writeZipEntry(w, "modlist.html", []byte(modlistHTML)); err != nil {
		return err
	}

	// Optional project config and resource packs are copied into overrides/.
	if err := addDirToZip(w, filepath.Join(bc.RootDir, "config"), "overrides/config"); err != nil {
		return err
	}
	return addDirToZip(w, filepath.Join(bc.RootDir, "resourcepacks"), "overrides/resourcepacks")
}

func (bc *buildContext) prepareCurseForgeMods() (curseforgeManifest, []manifestModRef, error) {
	manifest, manifestMods, skipped := bc.buildCurseForgeManifest()
	if len(manifestMods) == 0 {
		return curseforgeManifest{}, nil, fmt.Errorf("%w%d non-cf or modid-less entries)", errBuildCFNoCurseforgeSourcedMods, len(skipped))
	}
	if len(skipped) > noSkippedClientMods {
		return curseforgeManifest{}, nil, fmt.Errorf("build cf: %w: %s\nhint: use --build-type all or lock every client mod to a CurseForge modId/fileId", errUnrepresentableClientMods, strings.Join(skipped, ", "))
	}
	modFiles := make(map[string]string)
	for _, key := range bc.modsForTarget(domain.ScopeClient) {
		jarPath, err := bc.resolveModJar(key, bc.Lock.Mods[key])
		if err != nil {
			return curseforgeManifest{}, nil, fmt.Errorf("build cf: resolve mod %s: %w", key, err)
		}
		modFiles[key] = jarPath
	}
	if err := validateTarget(bc, modFiles, domain.ScopeClient, os.Stderr); err != nil {
		return curseforgeManifest{}, nil, err
	}
	return manifest, manifestMods, nil
}

// buildCurseForgeManifest assembles the manifest payload and the list of
// curseforge mods eligible for the layout. Mods whose source.type is not
// "curseforge", or whose lock entry lacks modId/fileId, are returned in
// the skipped slice so the caller can report them. The return order of
// manifest.Files is sorted by projectID+fileID for a stable on-disk file.
func (bc *buildContext) buildCurseForgeManifest() (curseforgeManifest, []manifestModRef, []string) {
	loaderID := fmt.Sprintf("%s-%s", bc.Loader, bc.LoaderVersion)
	if bc.LoaderVersion == "" {
		loaderID = bc.Loader + "-0"
	}
	m := curseforgeManifest{
		Minecraft: curseforgeMinecraft{
			Version: bc.McVersion,
			ModLoaders: []curseforgeModLoaderID{
				{ID: loaderID, Primary: true},
			},
		},
		ManifestType:    "minecraftModpack",
		ManifestVersion: 1,
		Name:            bc.Spec.PackName,
		Version:         bc.Spec.PackVersion,
		Author:          bc.Spec.Author,
		Overrides:       "overrides",
	}
	var refs []manifestModRef
	var skipped []string
	for _, key := range sortedLockKeys(bc.Lock.Mods) {
		locked := bc.Lock.Mods[key]
		scope := locked.Scope
		if scope == "" {
			scope = domain.ScopeShared
		}
		if scope == domain.ScopeServer {
			continue
		}
		if locked.Source.Type != domain.SourceCurseForge {
			skipped = append(skipped, key)
			continue
		}
		if locked.Source.ModID == 0 || locked.Source.FileID == 0 {
			skipped = append(skipped, key)
			continue
		}
		m.Files = append(m.Files, curseforgeManifestMod{
			ProjectID: locked.Source.ModID,
			FileID:    locked.Source.FileID,
			Required:  true,
		})
		refs = append(refs, manifestModRef{
			Key:       key,
			Name:      locked.Name,
			Version:   locked.Version,
			ProjectID: locked.Source.ModID,
			FileID:    locked.Source.FileID,
		})
	}
	sort.SliceStable(m.Files, func(i, j int) bool {
		if m.Files[i].ProjectID != m.Files[j].ProjectID {
			return m.Files[i].ProjectID < m.Files[j].ProjectID
		}
		return m.Files[i].FileID < m.Files[j].FileID
	})
	return m, refs, skipped
}

// renderCurseForgeModlistHTML summarizes the mods listed in the manifest.
func renderCurseForgeModlistHTML(m curseforgeManifest, refs []manifestModRef) string {
	var buf bytes.Buffer
	buf.WriteString("<!DOCTYPE html>\n")
	buf.WriteString("<html lang=\"en\">\n<head>\n")
	fmt.Fprintf(&buf, "  <meta charset=\"utf-8\">\n")
	fmt.Fprintf(&buf, "  <title>%s - %s</title>\n", html.EscapeString(m.Name), html.EscapeString(m.Version))
	buf.WriteString("</head>\n<body>\n")
	fmt.Fprintf(&buf, "  <h1>%s</h1>\n", html.EscapeString(m.Name))
	fmt.Fprintf(&buf, "  <p>Version: %s</p>\n", html.EscapeString(m.Version))
	fmt.Fprintf(&buf, "  <p>Minecraft: %s</p>\n", html.EscapeString(m.Minecraft.Version))
	if m.Author != "" {
		fmt.Fprintf(&buf, "  <p>Author: %s</p>\n", html.EscapeString(m.Author))
	}
	fmt.Fprintf(&buf, "  <p>Generated by mcmod on %s</p>\n", html.EscapeString(time.Now().UTC().Format(time.RFC3339)))
	buf.WriteString("  <ul>\n")
	for _, r := range refs {
		label := r.Name
		if label == "" {
			label = r.Key
		}
		ver := r.Version
		if ver == "" {
			ver = "?"
		}
		switch {
		case r.ProjectID > 0:
			fmt.Fprintf(&buf, "    <li><a href=\"https://www.curseforge.com/minecraft/mc-mods/%d\">%s</a> (%s)</li>\n",
				r.ProjectID, html.EscapeString(label), html.EscapeString(ver))
		default:
			fmt.Fprintf(&buf, "    <li>%s (%s)</li>\n",
				html.EscapeString(label), html.EscapeString(ver))
		}
	}
	buf.WriteString("  </ul>\n")
	buf.WriteString("</body>\n</html>\n")
	return buf.String()
}

// sortedLockKeys returns the lock's mod keys in stable, alphabetical order.
// Used by every layout writer so the produced zip is deterministic across
// runs (helps with diffing and with the "files sorted by projectID+fileID"
// contract in the CurseForge manifest).
func sortedLockKeys(mods map[string]domain.LockedMod) []string {
	keys := make([]string, 0, len(mods))
	for k := range mods {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// writeZipEntry writes a single in-memory byte slice into the zip under the
// given entry name. Centralized so the cf layout and the default layout
// share one path for "synthesized file" entries (manifest.json, modlist.html).
func writeZipEntry(w *zip.Writer, name string, data []byte) error {
	h := &zip.FileHeader{
		Name:   name,
		Method: zip.Deflate,
	}
	h.SetMode(0o644)
	wr, err := w.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = wr.Write(data)
	return err
}
