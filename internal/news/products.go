package news

import (
	"regexp"
	"strings"
)

// Product is a language, a framework or a tool that the news are about.
type Product struct {
	Name string
	Logo string // a file in website/logos, without .svg
	// Versions says where its versions are, see versions.go:
	//   "php"               the file php.md of https://github.com/endoflife-date/endoflife.date
	//   "npm:vite"          a package on npm
	//   "flutter"           Flutter's own list
	Versions string
	// Reported are its exact names in the CVE list: the company, |, and the product. A * is any
	// text. They must be exact, or a problem in "laravel-angular-cms" shows up as news about Angular.
	Reported []string
}

// Products are all of them. To add one, copy a line. Find the names for Reported in a CVE
// record about it, under "affected": https://github.com/CVEProject/cvelistV5/tree/main/cves
var Products = []Product{
	{"PHP", "php", "php", []string{"PHP Group|PHP"}},
	{"Laravel", "laravel", "laravel", []string{"laravel|framework"}},
	{"Symfony", "symfony", "symfony", []string{"Symfony|symfony/symfony", "symfony|symfony"}},
	{"Composer", "composer", "composer", []string{"composer|composer"}},
	{"Node.js", "node", "nodejs", []string{"nodejs|node", "Node.js|Node.js"}},
	{"React", "react", "react", []string{"react|react", "facebook|react", "Meta|react-server-dom-*"}},
	{"React Native", "react-native", "react-native", []string{"Facebook|react-native", "facebook|react-native"}},
	{"Next.js", "nextjs", "nextjs", []string{"vercel|next.js"}},
	{"Vue", "vue", "vue", []string{"vuejs|core", "vuejs|vue", "vue|vue"}},
	{"Nuxt", "nuxt", "nuxt", []string{"nuxt|nuxt"}},
	{"Angular", "angular", "angular", []string{"angular|angular"}},
	{"Svelte", "svelte", "svelte", []string{"sveltejs|svelte"}},
	{"SvelteKit", "svelte", "npm:@sveltejs/kit", []string{"sveltejs|kit"}},
	{"Vite", "vite", "npm:vite", []string{"vitejs|vite"}},
	{"Express", "express", "express", []string{"expressjs|express"}},
	{"NestJS", "nestjs", "npm:@nestjs/core", []string{"nestjs|nest"}},
	{"Python", "python", "python", []string{"Python Software Foundation|CPython"}},
	{"Django", "django", "django", []string{"djangoproject|Django"}},
	{"Go", "go", "go", []string{"Go standard library|*", "Go toolchain|*"}},
	{"Rust", "rust", "rust", []string{"rust-lang|rust", "rust-lang|cargo", "Rust|Cargo", "Rust Project|Cargo"}},
	{"Java", "java", "oracle-jdk", []string{"Oracle Corporation|Oracle Java SE"}},
	{"Spring Boot", "spring", "spring-boot", []string{"Spring|Spring Boot"}},
	{"Spring Framework", "spring", "spring-framework", []string{"Spring|Spring Framework"}},
	// ".NET 10.0 installed on Linux" has the numbers of the SDK, which are different.
	{".NET", "dotnet", "dotnet", []string{"Microsoft|.NET *.0", "Microsoft|.NET *.0 runtime", "Microsoft|ASP.NET Core *.0"}},
	{"Ruby", "ruby", "ruby", []string{"ruby-lang|Ruby", "ruby|ruby"}},
	{"Rails", "rails", "ruby-on-rails", []string{"rails|rails", "rubyonrails|*"}},
	{"Kotlin", "kotlin", "kotlin", []string{"JetBrains|Kotlin"}},
	{"Flutter", "flutter", "flutter", []string{"flutter|flutter", "dart-lang|sdk"}},
	{"PostgreSQL", "postgres", "postgresql", []string{"n/a|PostgreSQL", "PostgreSQL|PostgreSQL"}},
	{"MySQL", "mysql", "mysql", []string{"Oracle Corporation|MySQL Server"}},
	{"MariaDB", "mariadb", "mariadb", []string{"MariaDB|server", "MariaDB|MariaDB", "MariaDB|MariaDB Server"}},
	{"MongoDB", "mongodb", "mongodb", []string{"MongoDB|MongoDB Server"}},
	{"Redis", "redis", "redis", []string{"redis|redis"}},
	{"SQLite", "sqlite", "sqlite", []string{"SQLite|SQLite"}},
	{"Docker", "docker", "docker-engine", []string{"Docker|Docker Engine", "moby|moby"}},
	{"Git", "git", "git", []string{"git|git"}},
}

// reported finds the product with this name in the CVE list.
var reported = func() func(vendor, product string) *Product {
	type rule struct {
		name *regexp.Regexp
		of   *Product
	}
	var rules []rule
	for i := range Products {
		for _, name := range Products[i].Reported {
			pattern := strings.ReplaceAll(regexp.QuoteMeta(name), `\*`, `.*`)
			rules = append(rules, rule{regexp.MustCompile(`(?i)^` + pattern + `$`), &Products[i]})
		}
	}
	return func(vendor, product string) *Product {
		for _, r := range rules {
			if r.name.MatchString(vendor + "|" + product) {
				return r.of
			}
		}
		return nil
	}
}()

// ByName returns the product with this name, or nil.
func ByName(name string) *Product {
	for i := range Products {
		if Products[i].Name == name {
			return &Products[i]
		}
	}
	return nil
}
