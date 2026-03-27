package analyzer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/types"
)

// Analyze detects the technology stack of a project by scanning for marker files.
func Analyze(projectRoot string) (*types.ProjectInfo, error) {
	info := &types.ProjectInfo{
		RootDir: projectRoot,
	}

	checks := []struct {
		file    string
		detect  func(path string, info *types.ProjectInfo)
	}{
		{"go.mod", detectGo},
		{"package.json", detectNode},
		{"tsconfig.json", detectTypeScript},
		{"pyproject.toml", detectPythonPyproject},
		{"requirements.txt", detectPythonRequirements},
		{"Pipfile", detectPythonPipfile},
		{"Cargo.toml", detectRust},
		{"Gemfile", detectRuby},
		{"pom.xml", detectJavaMaven},
		{"build.gradle", detectJavaGradle},
		{"build.gradle.kts", detectKotlinGradle},
		{"Makefile", detectMake},
		{"Dockerfile", detectDocker},
		{"docker-compose.yml", detectDocker},
		{"docker-compose.yaml", detectDocker},
	}

	for _, check := range checks {
		fullPath := filepath.Join(projectRoot, check.file)
		if _, err := os.Stat(fullPath); err == nil {
			check.detect(fullPath, info)
		}
	}

	// Check for CI
	ciPaths := []string{
		".github/workflows",
		".gitlab-ci.yml",
		".circleci",
		"Jenkinsfile",
	}
	for _, ciPath := range ciPaths {
		fullPath := filepath.Join(projectRoot, ciPath)
		if _, err := os.Stat(fullPath); err == nil {
			info.HasCI = true
			break
		}
	}

	// Detect lockfile-based package manager
	lockFiles := map[string]string{
		"yarn.lock":         "yarn",
		"pnpm-lock.yaml":   "pnpm",
		"package-lock.json": "npm",
		"bun.lockb":         "bun",
		"poetry.lock":       "poetry",
		"Pipfile.lock":      "pipenv",
	}
	for lockFile, packageManagerName := range lockFiles {
		if _, err := os.Stat(filepath.Join(projectRoot, lockFile)); err == nil {
			info.PackageManager = packageManagerName
			break
		}
	}

	// Deduplicate
	info.Languages = dedupe(info.Languages)
	info.Frameworks = dedupe(info.Frameworks)
	info.BuildTools = dedupe(info.BuildTools)

	return info, nil
}

func detectGo(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "go")
	info.BuildTools = append(info.BuildTools, "go")
}

func detectNode(path string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "javascript")
	info.BuildTools = append(info.BuildTools, "npm")

	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	var packageJSON map[string]json.RawMessage
	if err := json.Unmarshal(data, &packageJSON); err != nil {
		return
	}

	// Check dependencies and devDependencies for known frameworks
	depSections := []string{"dependencies", "devDependencies"}
	allDeps := make(map[string]bool)

	for _, section := range depSections {
		if raw, ok := packageJSON[section]; ok {
			var deps map[string]string
			if err := json.Unmarshal(raw, &deps); err == nil {
				for dep := range deps {
					allDeps[dep] = true
				}
			}
		}
	}

	frameworkDetectors := map[string]string{
		"react":     "react",
		"next":      "nextjs",
		"vue":       "vue",
		"@angular/core": "angular",
		"express":   "express",
		"nestjs":    "nestjs",
		"@nestjs/core": "nestjs",
		"svelte":    "svelte",
		"nuxt":      "nuxt",
	}

	for dep, framework := range frameworkDetectors {
		if allDeps[dep] {
			info.Frameworks = append(info.Frameworks, framework)
		}
	}

	if allDeps["typescript"] {
		info.Languages = append(info.Languages, "typescript")
	}
}

func detectTypeScript(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "typescript")
}

func detectPythonPyproject(path string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "python")

	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	content := string(data)
	frameworkDetectors := map[string]string{
		"fastapi": "fastapi",
		"django":  "django",
		"flask":   "flask",
	}

	for keyword, framework := range frameworkDetectors {
		if strings.Contains(strings.ToLower(content), keyword) {
			info.Frameworks = append(info.Frameworks, framework)
		}
	}

	if strings.Contains(content, "[tool.poetry]") {
		info.BuildTools = append(info.BuildTools, "poetry")
	}
}

func detectPythonRequirements(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "python")
	info.BuildTools = append(info.BuildTools, "pip")
}

func detectPythonPipfile(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "python")
	info.BuildTools = append(info.BuildTools, "pipenv")
}

func detectRust(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "rust")
	info.BuildTools = append(info.BuildTools, "cargo")
}

func detectRuby(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "ruby")
	info.BuildTools = append(info.BuildTools, "bundler")
}

func detectJavaMaven(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "java")
	info.BuildTools = append(info.BuildTools, "maven")
}

func detectJavaGradle(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "java")
	info.BuildTools = append(info.BuildTools, "gradle")
}

func detectKotlinGradle(_ string, info *types.ProjectInfo) {
	info.Languages = append(info.Languages, "kotlin")
	info.BuildTools = append(info.BuildTools, "gradle")
}

func detectMake(_ string, info *types.ProjectInfo) {
	info.BuildTools = append(info.BuildTools, "make")
}

func detectDocker(_ string, info *types.ProjectInfo) {
	info.HasDocker = true
}

func dedupe(items []string) []string {
	seen := make(map[string]bool, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// SuggestItems returns registry items compatible with the detected project stack.
func SuggestItems(info *types.ProjectInfo, index *types.RegistryIndex) []types.RegistryItem {
	langSet := make(map[string]bool, len(info.Languages))
	for _, lang := range info.Languages {
		langSet[strings.ToLower(lang)] = true
	}

	// Also match frameworks as "languages" for compatibility matching
	for _, fw := range info.Frameworks {
		langSet[strings.ToLower(fw)] = true
	}

	var results []types.RegistryItem
	for _, item := range index.Items {
		for _, compat := range item.CompatibleWith {
			if compat == "*" || langSet[strings.ToLower(compat)] {
				results = append(results, item)
				break
			}
		}
	}
	return results
}
