package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	version, err := os.ReadFile("VERSION")
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read VERSION:", err)
		os.Exit(1)
	}
	targetVersion := strings.TrimSpace(string(version))

	if err := bumpManifest(targetVersion); err != nil {
		fmt.Fprintln(os.Stderr, "failed to update manifest.json:", err)
		os.Exit(1)
	}

	minAppVersion, err := readMinAppVersion()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read minAppVersion:", err)
		os.Exit(1)
	}

	if err := updateVersions(targetVersion, minAppVersion); err != nil {
		fmt.Fprintln(os.Stderr, "failed to update versions.json:", err)
		os.Exit(1)
	}

	fmt.Printf("bumped to %s (minAppVersion: %s)\n", targetVersion, minAppVersion)
}

func bumpManifest(version string) error {
	data, err := os.ReadFile("manifest.json")
	if err != nil {
		return err
	}

	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return err
	}

	manifest["version"] = version

	out, err := json.MarshalIndent(manifest, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile("manifest.json", append(out, '\n'), 0644)
}

func readMinAppVersion() (string, error) {
	data, err := os.ReadFile("manifest.json")
	if err != nil {
		return "", err
	}

	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", err
	}

	v, ok := manifest["minAppVersion"].(string)
	if !ok {
		return "", fmt.Errorf("minAppVersion not found or not a string")
	}

	return v, nil
}

func updateVersions(version, minAppVersion string) error {
	data, err := os.ReadFile("versions.json")
	if err != nil {
		return err
	}

	var versions map[string]any
	if err := json.Unmarshal(data, &versions); err != nil {
		return err
	}

	versions[version] = minAppVersion

	out, err := json.MarshalIndent(versions, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile("versions.json", append(out, '\n'), 0644)
}
