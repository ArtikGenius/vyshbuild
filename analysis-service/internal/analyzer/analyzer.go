package analyzer

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"

	"vyshbuild/analysis-service/internal/model"
)

// из каждого файла читаем не больше 1 МБ, этого хватает чтобы найти main
const maxScanSize = 1 << 20

var sourceExts = map[string]bool{
	".go": true, ".py": true, ".java": true, ".kt": true, ".cs": true,
	".c": true, ".h": true, ".cpp": true, ".cc": true, ".hpp": true,
	".js": true, ".ts": true, ".rs": true,
}

var buildFiles = map[string]bool{
	"go.mod": true, "makefile": true, "cmakelists.txt": true, "pom.xml": true,
	"build.gradle": true, "build.gradle.kts": true, "package.json": true,
	"cargo.toml": true, "requirements.txt": true, "pyproject.toml": true,
}

var buildExts = map[string]bool{".csproj": true, ".sln": true}

var entryFileNames = map[string]bool{
	"main.go": true, "main.py": true, "app.py": true, "main.js": true, "index.js": true,
	"index.ts": true, "main.ts": true, "program.cs": true, "main.rs": true,
}

var entrySignatures = []string{
	"func main()",
	"static void main(",
	"static void Main(",
	"fun main(",
	"int main(",
	"fn main()",
	"if __name__ == \"__main__\"",
	"if __name__ == '__main__'",
}

type Result struct {
	Success bool
	Checks  []model.Check
}

func Analyze(fileName string, data []byte) Result {
	if len(data) == 0 {
		return newResult([]model.Check{fail("Файл не пустой", "файл пустой (0 байт)")})
	}
	checks := []model.Check{pass("Файл не пустой", fmt.Sprintf("размер файла %d байт", len(data)))}

	if strings.EqualFold(path.Ext(fileName), ".zip") {
		checks = append(checks, checkArchive(data)...)
	} else {
		checks = append(checks, checkSingleFile(fileName, data)...)
	}
	return newResult(checks)
}

func checkArchive(data []byte) []model.Check {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return []model.Check{fail("Архив открывается", "не удалось открыть zip-архив, файл поврежден или это не zip")}
	}

	sources := 0
	buildFile, entryFile := "", ""
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || strings.HasPrefix(f.Name, "__MACOSX/") {
			continue
		}
		name := path.Base(f.Name)
		if buildFile == "" && isBuildFile(name) {
			buildFile = f.Name
		}
		if !isSource(name) {
			continue
		}
		sources++
		if entryFile == "" && (isEntryFileName(name) || hasEntrySignature(readZipFile(f))) {
			entryFile = f.Name
		}
	}

	checks := []model.Check{pass("Архив открывается", fmt.Sprintf("файлов в архиве: %d", len(zr.File)))}

	if sources > 0 {
		checks = append(checks, pass("Есть исходный код", fmt.Sprintf("найдено файлов с кодом: %d", sources)))
	} else {
		checks = append(checks, fail("Есть исходный код", "в архиве нет ни одного файла с исходным кодом"))
	}

	if buildFile != "" {
		checks = append(checks, pass("Есть файл сборки", "найден "+buildFile))
	} else {
		checks = append(checks, fail("Есть файл сборки", "не найден файл сборки (go.mod, pom.xml, CMakeLists.txt, Makefile, package.json, .csproj и т.п.)"))
	}

	checks = append(checks, entryCheck(entryFile))
	return checks
}

func checkSingleFile(fileName string, data []byte) []model.Check {
	name := path.Base(fileName)
	if !isSource(name) {
		return []model.Check{fail("Файл с исходным кодом", "расширение файла не похоже на исходный код, ожидается .zip архив или файл с кодом")}
	}

	entryFile := ""
	if isEntryFileName(name) || hasEntrySignature(data[:min(len(data), maxScanSize)]) {
		entryFile = name
	}
	return []model.Check{
		pass("Файл с исходным кодом", "файл "+name),
		entryCheck(entryFile),
	}
}

func entryCheck(entryFile string) model.Check {
	if entryFile == "" {
		return fail("Есть точка входа", "не найдена точка входа (main и т.п.)")
	}
	return pass("Есть точка входа", "точка входа в "+entryFile)
}

func isSource(name string) bool {
	return sourceExts[strings.ToLower(path.Ext(name))]
}

func isBuildFile(name string) bool {
	lower := strings.ToLower(name)
	return buildFiles[lower] || buildExts[path.Ext(lower)]
}

func isEntryFileName(name string) bool {
	return entryFileNames[strings.ToLower(name)]
}

func hasEntrySignature(content []byte) bool {
	for _, sig := range entrySignatures {
		if bytes.Contains(content, []byte(sig)) {
			return true
		}
	}
	return false
}

func readZipFile(f *zip.File) []byte {
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	data, _ := io.ReadAll(io.LimitReader(rc, maxScanSize))
	return data
}

func newResult(checks []model.Check) Result {
	ok := true
	for _, c := range checks {
		if !c.Passed {
			ok = false
		}
	}
	return Result{Success: ok, Checks: checks}
}

func pass(name, msg string) model.Check {
	return model.Check{Name: name, Passed: true, Message: msg}
}

func fail(name, msg string) model.Check {
	return model.Check{Name: name, Passed: false, Message: msg}
}
