package handbook

import "strings"

// Folders whose name isn't just the word with a capital letter.
var folderNames = map[string]string{
	"js": "JavaScript", "http": "HTTP", "node": "Node.js", "npm": "npm", "php": "PHP", "dotnet": ".NET", "csharp": "C#",
	"nextjs": "Next.js", "vue": "Vue", "ts": "TypeScript", "fastapi": "FastAPI",
	"github-actions": "GitHub Actions", "aws": "AWS",
	"powershell": "PowerShell", "matlab": "MATLAB", "fsharp": "F#", "ocaml": "OCaml", "objective-c": "Objective-C",
	"unreal": "Unreal Engine", "directx": "DirectX", "opengl": "OpenGL", "webgl": "WebGL", "sdl": "SDL", "glfw": "GLFW",
	"macos":        "macOS",
	"react-native": "React Native", "maui": ".NET MAUI", "ios": "iOS", "nestjs": "NestJS", "mysql": "MySQL", "mongodb": "MongoDB",
	"postgres": "PostgreSQL", "sqlite": "SQLite", "swiftui": "SwiftUI", "cocoapods": "CocoaPods", "typescript": "TypeScript", "dynamodb": "DynamoDB",
	"sqlalchemy": "SQLAlchemy", "pytorch": "PyTorch", "entity-framework": "Entity Framework", "tailwind": "Tailwind CSS", "nginx": "nginx", "pip": "pip",
	"wordpress": "WordPress", "cmake": "CMake", "sql-server": "SQL Server", "pnpm": "pnpm", "pandas": "pandas",
}

// FolderName returns the name of a language, framework or tool that has a folder in the
// handbook: "PHP" for "php".
func FolderName(folder string) string {
	if name, ok := folderNames[folder]; ok {
		return name
	}
	return strings.ToUpper(folder[:1]) + folder[1:]
}
