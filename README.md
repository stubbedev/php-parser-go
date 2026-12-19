# php-parser-go

A lossless PHP lexer and a fault-tolerant PHP parser in Go. It reads PHP
without running PHP.

The lexer matches `token_get_all` and the parser matches PHP's own grammar for
PHP 7.4 and 8.0 to 8.6, version by version, with `short_open_tag` off (`<?` is
inline HTML). CI checks both against real PHP binaries over the Laravel and
Symfony sources, and the parser's operator trees against nikic/php-parser.

It was built for the [Tusk PHP language server](https://github.com/Tusk-PHP/lsp)
and split out of it with its history.

```sh
go get github.com/stubbedev/php-parser-go
```

## Packages

| Package | What it holds |
| --- | --- |
| `token` | Token kinds, PHP versions (`token.PHP74` to `token.Latest`) and which kinds each version has |
| `lexer` | `lexer.Lex` turns source into tokens covering every byte; `lexer.LexCode` starts inside `<?php`; `lexer.Syntax` relexes only around an edit |
| `ast` | The syntax tree: node kinds, typed views, byte-offset spans, `ast.Walk`, and line helpers |
| `cursor` | What an editor's cursor is in: the call argument, array key, name or member access at an offset |
| `parser` | `parser.Parse` and `parser.ParseCode` build an `*ast.File` from source; `parser.Inspect` lends one for a single read; `parser.NewDocument` reparses a changing source incrementally |
| `names` | `names.Resolve` gives the fully qualified name of every class, function and constant name in a tree |
| `phpdoc` | `Doc.Parse` reads a doc comment into its summary, description and tags, with PHPStan and Psalm types |
| `symbols` | `symbols.Build` lists the classes, interfaces, traits, enums, members, functions, constants, class aliases and includes of a file |
| `consteval` | Evaluates constant expressions: literals, `.`, `dirname()`, `__DIR__`, `Foo::class`, arrays |
| `composer` | `composer.Load` reads a project's effective Composer autoload configuration and finds the file for a class as Composer does |
| `project` | `project.Index` maps every class, function and constant of a project to the files that declare it |
| `builtins` | Stubs for the functions, classes and constants each PHP version provides, generated from Reflection, and those of common PECL extensions |
| `phpfile` | `phpfile.Open` and `phpfile.Scan` read PHP files whose returned arrays and calls are evaluated without running PHP, with `env()` defaults, as framework discovery needs |
| `laravel` | `laravel.Discover` reads the facade aliases a Laravel app registers when it boots |
| `plugins/extension` | Building blocks the plugins share for analyzer extensions: return-type and assertion adapters, class-string arguments, signatures from codex members, per-member caches |
| `plugins/laravel` | Analyzer extensions that give Laravel's run-time magic its types, as Larastan does for PHPStan |
| `types` | PHP types as PHPStan and Psalm write them, in flat arenas: conversion from doc types, unions, subtyping, template binding |
| `codex` | `codex.Scan` reads a file's classes, functions and constants with their types; `codex.Codebase` follows inheritance, templates and members across a project |
| `analyzer` | `analyzer.New(codebase, config).File` checks function bodies for type errors as PHPStan and Psalm do, at their levels |
| `plugins/magento` | Magento 2's generated factories, proxies and extension attributes, ObjectManager and DataObject magic, as bitexpert/phpstan-magento does |
| `plugins/phpunit` | PHPUnit's mocks, stubs and assertions, as phpstan-phpunit does |
| `plugins/mockery` | Mockery's mocks and expectations, as phpstan-mockery does |
| `plugins/prophecy` | Prophecy's object prophecies, as phpstan-prophecy does |
| `plugins/assert` | Narrowing after webmozart/assert and beberlei/assert checks |
| `plugins/cakephp` | CakePHP's tables, associations, behaviors, entities and components, as cakephp-phpstan does |
| `plugins/codeigniter` | CodeIgniter 4's models, services, config and entities, as phpstan-codeigniter does |
| `plugins/yii` | Yii 2 and Yii 3 components, containers, ActiveRecord queries, relations and behaviors, as phpstan-yii2 does |
| `plugins/wordpress` | WordPress stubs, argument-dependent returns, filters and narrowing, as phpstan-wordpress does |
| `plugins/doctrine` | Doctrine ORM and ODM repositories, magic finders and query results, as phpstan-doctrine does |
| `plugins/drupal` | Drupal extension discovery, services, entity storages, queries and fields, as phpstan-drupal does |
| `plugins/symfony` | Symfony's container, parameters, console input, forms and messenger, as phpstan-symfony does |
| `plugins/laminas` | Laminas and Mezzio service and plugin managers, as phpstan-laminas-framework does |
| `plugins/nette` | Nette's DI services, components, validators and magic, as phpstan-nette does |
| `hostfs` | Reads absolute host paths, Windows drives and shares included, through an `fs.FS`, and compares them as the host does |

Positions are byte offsets into the source (`ast.Span{Start, End}`), so
`n.Span().Text(src)` returns the text of any node. `ast.NewLines(src)` maps offsets to
lines and columns and back, counting columns in bytes (`Position`,
`Offset`) or in UTF-16 code units as the Language Server Protocol does
(`UTF16Position`, `UTF16Offset`). A line ends at `\n`, `\r\n` or a lone
`\r`, as in PHP, so files written on Windows read the same.

## The tree

A tree is stored flat, outside the Go heap, with
[memory-go](https://github.com/stubbedev/memory-go): each node is a 16-byte
record and its children are 4-byte IDs, so a tree is one allocation that the
garbage collector never scans, however many trees a program keeps. A tree is
freed once neither its `File` nor any node taken from it is reachable;
`File.Close` frees it at once, and using one of its nodes after that panics.

Nodes are read through views, 16-byte values such as `ast.Call` or
`ast.Expr`, with an accessor per field (`call.Callee()`, `call.Args()`).
`n.Kind()` names a node's kind, and `ast.As[ast.Call](n)` narrows a view
when the kind matches; `ast.Narrow[ast.Call](n)` does the same and gives a
nil view otherwise. A missing child is a nil view (`IsNil`), and a list is
an `ast.Nodes[T]`. `n.ID()` and `File.Node` name a node by a 4-byte ID that
can be stored anywhere.

`File.Encode` writes a tree to disk in a binary form, and `ast.Decode`
reads it back about eight times faster than parsing the source again: the
tree's memory block is written and read as it is, behind a fixed header.
Decode checks the bytes against the source, the PHP version, the parse mode
and the build of this module, and returns `ast.ErrStale` or `ast.ErrCorrupt`
instead of a tree that doesn't belong to them. The bytes are in the byte
order of the machine that wrote them.

The kinds are declared once in `ast/gen/schema.go`; `just generate` writes
the views, the `Kind` constants and the builder the parser uses from it.

## Names

`names.Resolve(file, src)` resolves names the way PHP does, through the
namespace and the `use` imports in effect where each name is written, and
returns a table keyed by node ID. It covers references (`new Foo`, `foo()`,
`FOO`, types, attributes, `extends`, `catch`, trait uses), declarations (the
name of a class, function or top-level constant) and the imported names in
`use` statements. An unqualified function or constant inside a namespace
that no import covers has `Fallback` set: PHP tries the namespaced `Name`
first and the global `Global()` second. `self`, `parent`, `static`,
built-in types and `true`, `false` and `null` are left out. The results match
nikic/php-parser's NameResolver on the corpus. After `Document.Update` or `Replace`,
`names.Update(prev, tree, src, doc.Reused())` carries over the names of
every subtree the document copied and resolves only the rest; when an
import or namespace changed it resolves the whole tree again.

`table.Class(name, offset)` resolves a class name that is not a node of the
tree, such as one in a doc comment, through the namespace and imports in
effect at `offset`.

## Symbols

`symbols.Build(tree, src, names)` lists what a file declares, with resolved
names: classes, interfaces, traits and enums with their parents, interfaces,
traits and members; methods, properties (promoted constructor parameters
included), class constants and enum cases with visibility, `private(set)`,
modifiers, types and parameters; functions; and constants from `const` and
`define('NAME', ...)`; class names made by `class_alias()`, also when
`class_alias()` or `define()` runs in a `foreach` over a constant array;
and each
`require` and `include` with its path when the path is a constant
expression: relative to the including file (`__DIR__ . '/x.php'`,
`dirname(__FILE__) . '/x.php'`, or `$root . '/x.php'` after
`$root = dirname(__DIR__)`), relative to the working directory
(`'./x.php'`), searched on the include path (`'x.php'`), or absolute.
A path built from constants another file defines, such as
`ABSPATH . WPINC . '/load.php'`, is kept as parts (text, the file's dir,
constant references) for the project index to finish; constant values
keep their parts the same way.
Types are text with class names fully qualified
(`?\App\Model|int`), so they parse as PHPDoc types. Spans point back into
the source for the declaration, its name, its doc comment and default
values. A table needs no tree: `Table.Encode` and `symbols.Decode` store it
in the same kind of checked binary form as a tree, so an index of a whole
project loads without parsing it.

A table is walked by index without allocating: `NumClasses`/`ClassAt`,
`NumFunctions`/`FunctionAt`, `NumConstants`/`ConstantAt`,
`NumIncludes`/`IncludeAt` and `NumAliases`/`AliasAt` on the table,
`NumMembers`/`MemberAt`, `NumExtends`/`ExtendsAt`,
`NumImplements`/`ImplementsAt` and `NumTraits`/`TraitAt` on a class, and
`NumParams`/`ParamAt` on a method or function. Indexes count from 0
within their owner, and one past the end panics. A `define()` that only
runs while the constant is undefined, inside `if (!defined('X'))` or
after `defined('X') ||`, has the `Guarded` flag.

## Projects

PHP finds a class by loading a file that declares it, so a project's
names are tied together by its declarations, not by its framework.
`project.Index` holds the symbol table of every file and maps each fully
qualified name to the files that declare it. `Class`, `Function` and
`Constant` pick the declaration PHP would load: PHP's own (see
`builtins`), else the file Composer's autoloader reaches for a class,
else the earliest file in Composer's `files` list, else the declaration
that runs first from the scripts `SetLoadOrder` names (`index.php` for
WordPress), following their includes where they occur, else the only
declaration that runs unconditionally: a `define()` guarded by
`!defined()` only provides a default. A name made by `class_alias()` leads to the original
class. `ConstantValue` gives the string a constant holds once the files
it depends on are known. `Includes` and `IncludedBy` follow `require` and
`include` between files the way PHP resolves them: constants from other
files are filled in, `./` and `../` start from the working directory,
which is the dir of the entry scripts that reach the file or else the
project root, where CLI scripts such as `bin/console` are run, and other
relative paths try Composer's include paths, the working directory and
then the including file's dir. `Set` and `Remove` keep the index current
as files change.

`composer.Autoload` takes rules at run time the way a framework calls
Composer's `ClassLoader`: `AddPSR4(prefix, dirs...)` and
`AddClassMap(class, file)`, for example Drupal's `Drupal\{module}\` to
`modules/{module}/src`. `Candidates`, `ClassesAt` and the index see the
added rules; like `SetLoadOrder`, they change the index the way `Set`
does.

Paths are absolute native paths (`/srv/app` or `C:\app`), and files are
read through an `fs.FS` that names them as `hostfs.Name` does;
`hostfs.OS()` is the host's own, on Linux, macOS and Windows alike.
On Windows and macOS, whose file systems ignore case, paths that differ
only in case name the same file, as `hostfs.Same` and `hostfs.Key` say.
`composer.Load(host, dir)` finds the manifest and vendor dir as Composer
does: `COMPOSER` and `COMPOSER_VENDOR_DIR`, then the project's `config`,
then the global `config.json` in Composer's home (`COMPOSER_HOME`, else
the XDG config dir or `~/.composer`, or `%APPDATA%\Composer` on
Windows), with `~`, `$VAR`, `%VAR%` and `{$home}` expanded; the vendor
dir may sit outside the project. It reads the autoload maps Composer generated in
`vendor/composer`.
Those already merge the rules of every package and plugin, so nothing
framework-specific is needed. Before `composer install` it reads the
root `composer.json` rules instead, and `Source()` says which it read.
`Candidates(class)` lists the files Composer's `ClassLoader` tries, in
its order, without touching the disk; for every class of the corpus the
first one that exists is the file `ClassLoader::findFile` returns.
`ClassesAt(file)` gives the class names the rules expect in a file, to
check a namespace against its path or suggest one for a new file.
`IncludePaths()` lists the dirs Composer adds to the include path.

```go
fsys := hostfs.OS()
autoload, err := composer.Load(composer.Host{FS: fsys, LookupEnv: os.LookupEnv}, root)
if err != nil {
	return err
}
files, err := project.Workspace{FS: fsys, Dir: root, Autoload: autoload, Excludes: []string{"storage"}}.Sources()
if err != nil {
	return err
}
index := project.New(autoload, token.PHP84)
if err := index.Parse(fsys, files); err != nil {
	return err
}
if decl, ok := index.Class(`Illuminate\Support\Str`); ok {
	fmt.Println(decl.Path, decl.Symbol.Kind())
}
```

`Workspace.Sources` lists the workspace without the vendor dir, plus the
vendor dirs and files the autoload maps name, wherever they are; a
project without Composer leaves `Autoload` nil and gets every `.php`
file. The 6202 files of the corpus index in about 90 ms on 8 cores.
Laravel's facade aliases (`Route`, `DB`, ...) are registered at run time
by `AliasLoader`, so no file declares them. `laravel.Discover(fsys,
autoload)` reads them as Laravel would: the `aliases` of the app's
`config/app.php`, else of the framework's own, including
`Facade::defaultAliases()->merge([...])->toArray()`, followed by the
aliases packages declare for discovery in `vendor/composer/installed.json`,
less those `dont-discover` names. `Aliases.Source()` declares them in
PHP, to index under `laravel.Path`:

```go
aliases, err := laravel.Discover(fsys, autoload)
if err != nil {
	return err
}
table, err := symbols.Parse(aliases.Source(), token.PHP84)
if err != nil {
	return err
}
index.Set(laravel.Path, table)
```

Other names that only exist once code has run are not in any
declaration; index a stub file that declares them.

`builtins.Table(version)` holds the functions, classes, interfaces, enums
and constants of one PHP version, from stubs that `go generate
./builtins` writes with Reflection on each PHP from 7.4 up, run in the
official Docker images with the same extensions; `Release` and
`Extensions` say which build each comes from. Constants whose value
depends on the host, such as `PHP_EOL` or `PHP_OS`, have none. The
table also declares what PECL and unbundled extensions such as Redis,
Memcached, MongoDB, PDO drivers and Imagick provide, from JetBrains'
phpstorm-stubs, for every version; those stubs leave out anything
Reflection declares. `builtins.Source(version)` is the text the table is
parsed from, in the syntax of `builtins.Syntax`; `builtins.Inspect(version,
use)` lends `use` its tree and resolved names, and a table not built yet
is built from that same parse. An index declares the
builtins of its target version at its first lookup, so a polyfill never shadows a real
class, while on PHP 7.4 the polyfill of `str_contains` is the one that
counts.

## Types

`types.Type` is a PHP type as PHPStan and Psalm write it: refined ints
(`int<0, max>`, literals), strings (`non-empty-string`, `numeric-string`,
literals), `class-string<T>`, objects with type arguments, `static` and
`$this`, `list<T>`, `array<K, V>` and shapes, callables with signatures,
templates, conditional types, `key-of`, `value-of` and the other
operators, and references to class constants and type aliases. A type is
a 24-byte node in a `types.Arena` that hashes what it builds, so a type
built twice in an arena is one node and records store its 32-bit ID; a
`Type` is that ID with its arena. `Import` copies a type between arenas,
and `Freeze` drops an arena's hashing state once nothing more is added.

`Arena.FromDoc` converts a `phpdoc.Type` through a `types.Scope` that
resolves class names, templates and aliases. `Arena.Union` normalizes as
PHPStan's type combinator does: `true|false` is `bool`, ranges and
literals merge, arrays and shapes combine, and more than 64 literals of a
kind widen. `Checker.Contains` decides whether a type holds every value of
another, asking a `types.Hierarchy` about classes, and `Arena.Map`
replaces atoms of a type, as when binding templates. `String` prints the
canonical form, which converts back to the same type.

## Codex

`codex.Scan(tree, src, names)` reads what a type checker needs from a
file: classes, interfaces, traits and enums with their parents,
templates (bound, default, variance), `@extends`, `@implements` and
`@use` arguments (on the class or on the `use` of the trait), mixins, type aliases and their imports, trait
`insteadof` and `as` rules and `@property` and `@method` members; and for
each method, property, constant, enum case and function its native and
doc types, parameters with `@param-out`, `@param-closure-this` and defaults, templates,
`@throws`, assertions, `@self-out`, doc flags (`@deprecated`,
`@internal`, `@final`, `@immutable`, `@readonly`, `@pure`) and the
literal type of each default and constant value. A `@phpstan-` tag wins
over a `@psalm-` one, which wins over a plain one. A doc type that does
not convert is an issue of the file, with its span. A file is one block
of memory, types included; `File.Encode` and `codex.Decode` store it in
the same checked form as a symbol table.

`codex.New(index, version)` makes a codebase over a `project.Index`;
`Set(path, file)` and `Remove(path)`, called after the index's, keep it
in step with the index. Each returns the lower-case names of the classes
the codebase had worked out that the change touches: those the file
declares or names with `class_alias()`, before and after, and every
class built on them, so the caller knows which analyses to redo. Other
classes keep their work.
`Class(name)` follows the declaration the index picks and works out, on
first use, each ancestor with its template arguments in the class's own
terms, and its members in PHP's order: its own, those of the traits it
uses, then its parent's and its interfaces', with real members before
`@property` and `@method` ones. A `Lookup` gives a member's type in the
class it was looked up on: templates bound through the hierarchy, `self`
in a trait and `static` bound to that class, and doc types a member
without them inherits from the one it overrides; an inherited return doc type
that the member's own native type does not contain gives way to the native
type, as PHPStan decides it. `Expand` resolves type
aliases, constant references (`self::STATUS_*`), enum cases and
`key-of`/`value-of`. Lookups may run on several goroutines at once: a
class once worked out is read without a lock, and only working out a new
one is serialized; `Set` and `Remove` must not run alongside them. The
codebase is the `types.Hierarchy` of a
`types.Checker`, so `Collection<User>` holds a `Users` that extends
`Base<int, User>`.

PHP's own declarations come from `builtins`, with the doc types of
PHPStan's function map and stubs laid over them, and templates from an
embedded stub file as PHPStan and Psalm ship them: `Traversable`,
`Iterator`, `ArrayAccess`, `Generator` and the SPL containers are
generic, and `array_map`, `array_keys` and the `is_*` functions say what
they do with their arguments. Each layer replaces only the doc types,
templates, assertions and throws it declares, so `explode` keeps
PHPStan's `non-empty-string` separator under the stub's `list<string>`
return.

```go
cb := codex.New(index, token.PHP84)
for path, src := range sources {
	err := parser.Inspect(src, token.PHP84, func(tree *ast.File) {
		resolved := names.Resolve(tree, src)
		index.Set(path, symbols.Build(tree, src, resolved))
		cb.Set(path, codex.Scan(tree, src, resolved))
	})
	if err != nil {
		return err
	}
}
if users, ok := cb.Class(`App\Users`); ok {
	all, _ := users.Method("all")
	fmt.Println(all.Type(types.NewArena()))
}
```

## Analyzer

`analyzer.New(codebase, analyzer.Configure(level))` checks function, method
and closure bodies against the codex. Levels follow PHPStan's 0 to 9:
`Configure` turns on the codes of the level, nullable arguments and returns
from level 8 and `mixed` arguments from level 9; `DefaultLevel` is 8. A
`Config` can then change the severity of single codes (`Off`, `Info`,
`Warning`, `Error`), set `Strict` flags (`StrictNulls`, `StrictMixed`,
`StrictFloats`, which rejects `int` where `float` is expected) and register
extensions.

`File(analyzer.Input{Tree, Src, Names, Scan})` walks a file whose scan the
codebase holds and returns a `Result`; `Result.Issues()` lists the issues,
each with a code, a severity and a span, valid until the analyzer's next
call. `Issue.Message()` formats the message on demand. The codes follow
mago's names (`undefined-variable`, `non-existent-method`,
`invalid-argument`, `possibly-null-method-call`, ...). An `Analyzer` keeps
its working memory between files and serves one goroutine; make one per
goroutine over the same codebase.

`Inspect(input, arena)` runs the same analysis into an arena the caller
owns and also records the type of every expression and the variables at
the start of every statement: `TypeOf(node)`, `TypeAt(offset)`,
`Variables(stmt)` and `VariablesAt(offset)` read them, for a language
server's hovers and completions. `File` records nothing.

Variables carry types through each body: branches, ternaries, `switch`
fallthrough, `break`, `continue` and `finally` merge them; a loop is
walked until the variables at its head stop changing, with literal types
widened after two rounds; a `catch` sees the variables as they were at
each call or `throw` of the `try` that could have thrown; `$a = &$b` and
`foreach (... as &$v)` keep aliases in step; `++` and `--` widen to
`int`; and after `extract()` unknown variables are not reported.
`instanceof`, comparisons with `null` and literals, `isset`, `empty`,
truthiness, `match (true)`, `switch (true)`, `assert()`, `count()`
compared with a number, `gettype()`, `get_class()` and `::class`
compared with a name, strict `in_array()`, `array_key_exists()`,
`function_exists`, `defined`, `class_exists`, `method_exists`,
`property_exists` and the `@assert` tags of the
called function or method narrow them, for variables and for
`$var->property` and `$var['key']` chains alike; `isset` and
`array_key_exists` make an optional shape key present. Narrowing
intersects and subtracts types, so `$suit !== Suit::Hearts` leaves the
other cases. A parameter's doc type counts where the native type allows
it, with the native union members it does not describe and a `null`
default added, as PHPStan decides it. By-reference arguments define their
variables. Calls bind class templates from the receiver's type arguments,
infer method and function templates from the arguments and resolve
conditional return types; a closure without a return type returns what
its `return` statements do. A closure passed for a parameter with
`@param-closure-this` has that `$this`, bound through the receiver and the
templates inferred from the earlier arguments. A variable defined in an `if`
on an unchanged variable is defined when a later condition on that variable
holds again.

Control flow is checked as PHPStan does it: a function, method or closure
with a return type other than `void`, `never` or `mixed` whose end can be
reached (`missing-return-statement`); the first statement after a
`return`, `throw`, `exit`, `break`, `continue`, a call that returns
`never` or a branch that always ends (`unreachable-code`); `instanceof`,
`===`, `!==`, type-checking calls and their `@phpstan-assert-if-true`,
`&&`, `||`, `!`, ternaries and `if`, `elseif` and loop conditions that are
always true or always false (`redundant-condition`,
`impossible-condition`), except on `mixed`, on properties, in traits, in a
loop's first pass, on `while (true)` and on the last condition of a chain
whose `else` throws; and a `match` without `default` whose arms leave
values of the subject unhandled (`match-not-exhaustive`). A branch whose
condition is always false is not analysed. The optional
`unused-variable` and `unused-parameter` codes report variables written
but never read and parameters never read (`compact()` reads, and
`extract()`, `func_get_args()`, by-reference and promoted parameters and
methods that implement or override another are left alone);
`missing-throws-docblock` reports exceptions thrown or declared by a
called function that no `catch` and no `@throws` of the function covers.

It reports undefined and possibly undefined variables; classes,
functions, methods, properties and constants that do not exist; too few
or too many arguments; arguments and return values of the wrong type,
or of a type that might be wrong; method calls and property reads on
`null`, possibly `null`, or a scalar; and the codex's doc types that do
not convert. Below level 9 `mixed`, plain `array` and the keys of plain
arrays are accepted where a more precise type is expected, and `int`
where `float` is. Outside `declare(strict_types=1)` an object with
`__toString` is accepted where a `string` is.

It checks access: private and protected methods, properties and
constants used outside the classes that may see them (traits and closures
outside a class are not judged), writes past `private(set)` and
`protected(set)`, instance methods called statically, readonly properties
written outside the declaring class or its constructor, and named
arguments that match no parameter. It checks values: property
assignments against the property's type, offsets on sealed and optional
shape keys and on values that have no offsets, arithmetic and
concatenation on arrays and objects, arrays and objects without
`__toString` echoed, printed, interpolated or cast to `string`, and
yielded keys and values against the declared `Generator`. Once per
class it checks declarations: `new` on abstract classes, interfaces and
enums, abstract methods left unimplemented, overrides of final methods
and classes, `#[\Override]` on a method that overrides nothing,
overrides whose return or parameter types share no value with the
overridden ones, doc types the native type rules out, enum case values of
the wrong type, and generic classes named without type arguments. The
optional codes report use of `@deprecated` and `@internal` (outside the
root namespace) elements, and calls from `@pure` functions to functions
that return `void`. `str_replace`, `preg_replace` and their kin return a
string or an array as the subject is one, and `hrtime` follows its flag.

Comments suppress issues: `@phpstan-ignore-line`,
`@phpstan-ignore-next-line` and `@phpstan-ignore identifier, ...` (on a
line of code for that line, alone for the next line, with PHPStan's
identifiers mapped to the codes they cover), `@psalm-suppress Name` and
mago's `@mago-expect analysis:code` and `@mago-ignore analysis:code` (for
the statement or declaration that follows, or the line they end). The
optional `unused-pragma` code reports a suppression that matched nothing.
A `Baseline` collects issues per path, code and message with a count,
writes them one per line as ``count code "path" "message"``, reads them
back and filters a later run's issues.

Extensions adapt the analysis to a framework: a `ReturnTypeExtension`
gives the return type of the functions and methods it names, given the
argument types and the receiver; a `TypeSpecifyingExtension` narrows
arguments or the receiver of such calls in a condition; a
`ClosureThisExtension` gives the `$this` of a closure passed to such a call; a
`MethodsExtension` and a `PropertiesExtension` supply the methods and
properties a class has at run time, given the class, the receiver's type
and the name in a `MemberAccess`; a `PropertyTypeExtension` refines the
type of declared properties for a receiver; a `GlobalsExtension` types
`global $x`; a `ContractExtension` marks functions that implement an
outside contract, so their unused parameters are not reported; a
`SelfOutExtension` gives a receiver's type after a call, alongside
`@phpstan-self-out`. A `Call` carries argument names and the enclosing
class and function. Plugins register their own issue codes with
`analyzer.RegisterCode` at package initialization; a hook reports one
through `Call.Report`, and it follows levels, severities, suppression
comments and baselines like a built-in code. Without extensions the
analysis pays nothing for them.

A method a class lacks resolves through extensions, then `@mixin`, then
`__call` or `__callStatic` with their declared return type. Members
found on one part of an intersection bind `static` to the whole
intersection, and `$obj[...]` on `ArrayAccess` goes through `offsetGet`
and `offsetSet`. `Codebase.SupplyClasses` supplies the source of classes
the index does not know, such as generated ones, on demand.

```go
a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
for _, issue := range a.File(analyzer.Input{Tree: tree, Src: src, Names: resolved, Scan: scan}).Issues() {
	fmt.Println(issue.Span, issue.Code, issue.Message())
}
```

### Laravel

`plugins/laravel` adapts the analyzer to a Laravel app. `laravel.Discover(fsys,
autoload, sources)` reads, once per project and without running PHP, what
the app configures: the guards and user models of `config/auth.php` (the
app's or the framework's), the container's core aliases from
`Application::registerCoreContainerAliases`, and from the given source files
the `macro()` calls, the `$casts` and `casts()` arrays of models and the
related model of relation methods that declare no generics.
`laravel.Extensions(codebase, app)` turns that into the analyzer's
extensions; build one set per `Analyzer`, as each keeps caches for its own
goroutine, and build them again when the codebase changes.

```go
app, err := laravel.Discover(fsys, autoload, sources)
cfg := analyzer.Configure(analyzer.DefaultLevel)
cfg.Extensions = laravel.Extensions(cb, app)
a := analyzer.New(cb, cfg)
```

With them the analyzer knows:

- the user of `auth()->user()`, `Auth::user()`, `$request->user()` and
  `Auth::guard('admin')->user()` as the model of the guard's provider, or
  `null`;
- `Model::where()`, `Model::find()` and every other builder method called
  on a model, the model's own builder from `newEloquentBuilder`, local
  scopes (`scopeActive` as `active()`) and dynamic `where{Column}` calls;
- relation methods read as properties (`$user->posts` as
  `Collection<int, Post>`, `$post->author` as `User`), accessors
  (`getNameAttribute` and `Attribute<TGet, TSet>`) and casts (scalar casts,
  dates, enums, `AsCollection` and custom `CastsAttributes<TGet, TSet>`);
- `Model::factory()` as the model's factory (from `newFactory`, the
  `@use HasFactory<...>` argument or the naming convention), and `create()` and `make()` as
  one model or, after `count()`, a collection of them;
- macros registered with `macro()` on a class, a facade or a typed
  parameter, with the closure's signature, and `$this` inside the macro's
  closure as the class it extends;
- methods of contracts the container binds to a concrete class
  (`Illuminate\Contracts\Auth\Factory` to `AuthManager`, filesystems to
  `FilesystemAdapter`) and of `@mixin` classes, generic ones bound through
  the receiver (`$user->posts()->first()` as `Post|null`);
- `$request->route('param')` as `mixed`.

Column types come only from `@property` tags and casts; the database schema
is not read.

`plugins/magento` gives Magento 2's generated and magic code its types, as
bitexpert/phpstan-magento does for PHPStan. `magento.Discover(fsys,
autoload)` runs once per installation: it finds the modules
`registration.php` registers in `app/code` and in Composer's autoload
files, and reads their `etc/di.xml` preferences and
`etc/extension_attributes.xml`. Factories, proxies, interceptors,
extension attributes and search results only exist after
`setup:di:compile`; `app.Generate(index, app.Referenced(index, sources))`
returns the PHP sources of those the project refers to and the index
lacks, under `generated/code`, to index like any other file.
`magento.Extensions(codebase, app)` types `ObjectManager::get` and
`create` by their class argument and its preference, and the magic
`getX`, `setX`, `unsX` and `hasX` methods of `DataObject` subclasses.

`phpunit.Extensions(codebase)`, `mockery.Extensions(codebase)`,
`prophecy.Extensions(codebase)` and `assert.Extensions(codebase)` give the
analyzer what these libraries do at run time, whether or not the
installed version annotates its methods. Build one set per `Analyzer`.
`createMock(X::class)` and its relatives are `MockObject&X`, `createStub`
is `Stub&X`, and `getMockBuilder(X::class)` keeps `X` through its chained
calls to `getMock()`. PHPUnit's `assert*` methods and functions narrow
the checked value. `Mockery::mock()`, `spy()`, `namedMock()` and
Laravel's `$this->mock()` are `MockInterface&X` from `X::class`, `'A, B'`,
`'X[method]'`, `alias:` and `overload:` arguments, and `shouldReceive()`,
`allows()` and `expects()` lead to an `Expectation`.
`prophesize(X::class)` is `ObjectProphecy<X>`, `reveal()` is `X`, and the
prophesied class's methods are `MethodProphecy`. webmozart/assert's
`Assert::*` and beberlei/assert's `Assertion::*` checks, with their
`nullOr*`, `all*` and `allNullOr*` forms, narrow the asserted value.
Data providers, `@covers` and `Assert::that()` chains are not checked.

`plugins/cakephp` adapts the analyzer to a CakePHP app.
`cakephp.Discover(fsys, autoload, sources)` reads, once per project and
without running PHP, the app namespace of `config/app.php` and, from the
given sources, tables' associations, behaviors and entity classes and
the columns migrations add. `cakephp.Extensions(codebase, app)` types
`fetchTable()` and `getTableLocator()->get()` as the table class, a
table's finders and `get()`, `newEntity()` and the rest by its entity,
associations read as table properties with the target table's methods,
behaviors' methods, `findBy{Field}` finders, components and helpers, and
entity properties from accessors, associations and migration columns.

`plugins/codeigniter` adapts the analyzer to a CodeIgniter 4 app.
`codeigniter.Discover(fsys, sources)` reads the app namespace, the models
and the tables migrations create with `$this->forge`.
`codeigniter.Extensions(codebase, app)` types `model()`, `config()`,
`service()`, `single_service()` and `Factories::get()` as the class they
return, `find()`, `findAll()` and `first()` by the model's
`$returnType`, entity attributes through `$datamap`, `$dates`, `$casts`,
getters and migrated columns, and the request's `getGet()`, `getPost()`
and `getServer()`. Neither plugin reads the database.

`plugins/yii` adapts the analyzer to a Yii 2 or Yii 3 app.
`yii.Discover(fsys, autoload, sources)` reads, once per project and
without running PHP, the components and container definitions of a Yii
2 app's configs (following `require`, variables and
`ArrayHelper::merge`) with each application class's core components, or
the DI definitions of a Yii 3 app's `config/.merge-plan.php`, and from
the sources the `behaviors()`, query classes and relation getters.
`yii.Extensions(codebase, app)` types `Yii::$app->x` and `get('x')` as
the configured class, `getIdentity()` as the identity class,
`Yii::createObject()`, `Yii::$container->get()` and PSR containers by
the class or id asked for, `find()`, relations, `one()` and `all()` with
the model bound, relation getters and other getters read as properties,
and attached behaviors' members. Attribute types come from `@property`
tags only.

`plugins/wordpress` adapts the analyzer to WordPress plugins and themes,
as szepeviktor/phpstan-wordpress does for PHPStan.
`wordpress.Discover(fsys, sources)` reads the project once: whether it
contains WordPress core, WooCommerce or WP-CLI, and the doc comment above
each `apply_filters()` call, whose first `@param` is the type the hook
returns. `Site.Stubs(wordpress.Core)` gives the declarations the project
lacks, from php-stubs/wordpress-stubs and phpstan-wordpress's
constants, to index under `wordpress.Scheme` paths, with
`wordpress.WooCommerce` and `wordpress.WPCLI` for those stubs; a project
that contains core gets none, and `Site.Excludes()` lists the core files
WordPress never loads with the rest. `wordpress.Extensions(codebase,
site)` types `get_post()`, `get_posts()`, `current_time()`,
`wpdb::get_results()` and others by their arguments, narrows after
`is_wp_error()`, ends the flow at `wp_die()`, types documented filters,
and `shortcode_atts`, `wp_slash`, `trailingslashit`, `wp_parse_url` and
`esc_sql` by their arguments. `go generate ./plugins/wordpress` fetches
the pinned, checksummed stub releases again.

`plugins/doctrine` adapts the analyzer to Doctrine ORM and MongoDB ODM
in any framework. `doctrine.Discover(fsys, sources)` reads entity and
document mappings once, from attributes, `@ORM\`/`@ODM\` annotations and
XML mapping files. `doctrine.Extensions(codebase, mapping)` types
`getRepository(X::class)` as the mapped repository or
`EntityRepository<X>`, repository finders on repositories without
generics, the magic `findByField`, `findOneByField` and `countByField`
for mapped fields, and the results of queries built from
`createQueryBuilder()` or `select()->from()`, selected fields as shapes
of their column types. Queries with functions, joined selections or
`indexBy` keep their declared types.

`plugins/drupal` adapts the analyzer to a Drupal site, as phpstan-drupal
does for PHPStan. `drupal.Discover(fsys, autoload)` reads once, without
running PHP, what Drupal assembles at boot: the Drupal root, every
module, theme and profile by its `*.info.yml`, the services of every
`*.services.yml`, the entity types of `#[ContentEntityType]`,
`#[ConfigEntityType]` and their annotations, and the hooks of `*.api.php`
files. Composer does not autoload extensions, so `site.Sources(fsys)`
lists what Drupal loads itself to index beside the workspace.
`drupal.Extensions(codebase, site)` types `\Drupal::service()` and
container `get()` by service id, `getStorage()` and its `load()`,
`loadMultiple()` and `create()` by entity type, entity queries, and
fields read as properties of content entities; `site.Filter` removes
unused-parameter issues from hook implementations.

`plugins/symfony` adapts the analyzer to a Symfony app.
`symfony.Discover(symfony.Project{FS, Autoload, Sources, Container})`
reads, once per project and without running PHP, the services, aliases,
parameters and message handlers of the compiled container (`Container`,
else the `*Container.xml` that `cache:warmup` leaves in
`var/cache/dev`), or without one `config/services.yaml`; and from the
app's sources the console arguments and options of `configure()` and
`#[Argument]`/`#[Option]` parameters, form types' `data_class`, and
`#[AsMessageHandler]` handlers. `symfony.Extensions(codebase, app)`
types container and `AbstractController` `get()` by service id,
parameters by their values, `getArgument()` and `getOption()` by their
definitions, forms by their data, `HandleTrait::handle()` by the
handler's return, envelopes' stamps, `dispatch()`, `deserialize()`,
`denormalize()` and `CacheInterface::get()`, and request bags with
non-null defaults.

`plugins/laminas` gives Laminas and Mezzio their service types, as
slam/phpstan-laminas-framework does for PHPStan.
`laminas.Discover(fsys, autoload)` reads, once per project, module
`getConfig()` methods, Mezzio config providers, `config/autoload/*.php`
and the defaults of laminas-mvc and each plugin manager.
`laminas.Extensions(codebase, app)` types `get()` and `build()` on
containers and plugin managers, controller plugins and view helpers,
`AbstractOptions` properties through their getters, and
`Adapter::query()` by its mode.

`plugins/nette` does the same for Nette, after phpstan/phpstan-nette.
`nette.Discover(fsys, autoload)` reads the services of the app's NEON
config, following `includes`. `nette.Extensions(codebase, app)` types
`getService()` from it, `getComponent()` and `$this['name']` from
`createComponent<Name>` factories, narrows values checked by
`Validators` and `Arrays::isList`, and types `Html` magic methods,
SmartObject properties and events, `Helpers::falseToNull` and the
properties of `Row`, `ActiveRow` and Nette's other open objects.

## Doc comments

`File.Docs()` lists the doc comments of a tree and `phpdoc.Doc.Parse(src,
span)` parses one. A `Doc` holds the summary, the description and the tags,
and reuses its memory when it parses the next comment. Typed tags (`@param`,
`@return`, `@var`, `@throws`, `@property`, `@method`, `@template`,
`@extends`, `@implements`, `@use`, `@mixin`, type aliases and imports,
assertions, `@param-out`, `@param-closure-this`, `@self-out`), with or without a `psalm-` or
`phpstan-` prefix, carry their type as a tree: unions, intersections,
nullables, generics, array and object shapes, callables, conditional types,
literals, constant fetches with wildcards, `T[]` and `T[K]`. A malformed type
is an entry in `Doc.Errors`, and the tag keeps the text after it as its
description. `Doc.Names()` lists the class names in the types, to resolve with
`table.Class(name.Text(), name.Span().Start)`; template names declared by the
comment or its class are left to the caller. Every doc comment of the corpus
parses without errors, and every type reparses to itself when printed.

## Example

```go
src := `<?php function greet(string $name): string { return "Hi $name"; }`
file, err := parser.Parse(src, token.PHP84)
if err != nil {
	return err
}
defer file.Close()
for _, e := range file.Errors {
	fmt.Println("syntax error:", e.Message, e.Span)
}
ast.Walk(file.Program(), func(n ast.Node) bool {
	if fn, ok := ast.As[ast.FunctionDecl](n); ok {
		fmt.Println("function", fn.Name().Span().Text(src))
	}
	return true
})
```

## Broken code

The parser never gives up on a file. A syntax error becomes an entry in
`File.Errors` and a `Bad*` node in the tree, and parsing carries on after it,
so a file being typed still has a tree. Inside a class, a block left open
by a missing `}` ends at the next `public`, `protected` or `private`, so the
methods after it are still members of the class. Constructs PHP accepts but warns about
go to `File.Warnings`. A panic inside the parser is recovered and reported as
an error in `File.Errors`. `Parse` itself returns an error only when it cannot
get memory for the tree.

A tree read once and thrown away, as an indexer reads each file, can come
from `parser.Inspect(src, version, use)` instead: it hands `use` the tree in
the parser's own memory, without copying it out, and closes it when `use`
returns.

## Edits

`parser.NewDocument(src, version, mode)` parses a source and keeps what it
needs to parse the source's next version quickly. `Update(src)` relexes from
the last `;`, `{` or `}` before the change to the first one after it where the
lexer is back in step, and copies from the previous tree every statement,
class member, and array item or call argument of 32 tokens or more that the
change cannot affect, parsing only the rest. `Replace(start,
end, text)` does the same for an edit whose byte range is known, as an
editor reports it, without comparing the old and new source. The tree
either returns is the one `parser.Parse` would build, byte for byte. A document owns
its tree: `Update` closes the previous one, and `Close` frees the last.
`Reused()` lists the subtrees the last update copied, for `names.Update`. On
the class files of the corpus over 20 KB, an edit inside one method updates
in about 70 µs against about 200 µs to parse the file again; an edit in the
middle of each corpus file takes about half the time of a parse. A file of
many tiny array items, such as a generated lookup table, gains nothing and
updates slightly slower than a fresh parse.

## Development

The tools come from the Nix flake (`nix develop`, or `direnv allow`); `just`
lists the recipes.

```sh
just check     # vet, lint, test, build
just compare   # install the corpus, then test against the PHP on PATH
```

The comparison tests read the Composer packages pinned in `testdata/corpus`
and run each PHP named in `PHP_TOKENIZERS`, separated by `;`:

```sh
PHP_TOKENIZERS='php;docker run --rm -i -v /tmp:/tmp:ro php:7.4-cli php' go test ./lexer ./parser
```

Without the corpus or a PHP they skip locally and fail in CI.

## License

MIT, as the language server it comes from.
