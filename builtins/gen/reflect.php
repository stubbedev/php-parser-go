<?php

const UNKNOWN = '\UNKNOWN';
const RELATIVE_TYPES = ['self', 'static', 'parent'];
const OPEN_TYPES = ['mixed', 'null'];
const ENUM_INTERFACES = ['UnitEnum', 'BackedEnum'];
const LITERAL_CONSTANTS = ['true', 'false', 'null'];
const HOST_CONSTANTS = [
    'DEFAULT_INCLUDE_PATH', 'DIRECTORY_SEPARATOR', 'PATH_SEPARATOR', 'PEAR_EXTENSION_DIR', 'PEAR_INSTALL_DIR',
    'PHP_BINARY', 'PHP_BINDIR', 'PHP_CONFIG_FILE_PATH', 'PHP_CONFIG_FILE_SCAN_DIR', 'PHP_DATADIR', 'PHP_DEBUG',
    'PHP_EOL', 'PHP_EXTENSION_DIR', 'PHP_EXTRA_VERSION', 'PHP_FD_SETSIZE', 'PHP_LIBDIR', 'PHP_LOCALSTATEDIR',
    'PHP_MANDIR', 'PHP_MAXPATHLEN', 'PHP_OS', 'PHP_OS_FAMILY', 'PHP_PREFIX', 'PHP_RELEASE_VERSION',
    'PHP_SHLIB_SUFFIX', 'PHP_SYSCONFDIR', 'PHP_VERSION', 'PHP_VERSION_ID', 'PHP_ZTS',
];

if (($argv[1] ?? '') === 'meta') {
    $extensions = get_loaded_extensions();
    sort($extensions);
    echo json_encode(['version' => PHP_VERSION, 'extensions' => $extensions]);
    exit;
}

function has($object, string $method): bool
{
    return method_exists($object, $method);
}

function typeOf(?ReflectionType $t): string
{
    if ($t === null) {
        return '';
    }
    if ($t instanceof ReflectionUnionType) {
        return implode('|', array_map(function (ReflectionType $u) {
            return $u instanceof ReflectionIntersectionType ? '(' . typeOf($u) . ')' : typeOf($u);
        }, $t->getTypes()));
    }
    if ($t instanceof ReflectionIntersectionType) {
        return implode('&', array_map('typeOf', $t->getTypes()));
    }
    $name = $t->getName();
    $lower = strtolower($name);
    $text = $t->isBuiltin() || in_array($lower, RELATIVE_TYPES, true) ? $name : '\\' . $name;
    return $t->allowsNull() && !in_array($lower, OPEN_TYPES, true) ? '?' . $text : $text;
}

function exportValue($v): string
{
    if (is_float($v) && is_nan($v)) {
        return '\NAN';
    }
    if (is_float($v) && is_infinite($v)) {
        return $v > 0 ? '\INF' : '-\INF';
    }
    if (is_object($v) && interface_exists('UnitEnum', false) && $v instanceof UnitEnum) {
        return '\\' . get_class($v) . '::' . $v->name;
    }
    if (is_object($v) || is_resource($v)) {
        return UNKNOWN;
    }
    if (is_array($v)) {
        $items = [];
        foreach ($v as $key => $item) {
            $items[] = var_export($key, true) . ' => ' . exportValue($item);
        }
        return '[' . implode(', ', $items) . ']';
    }
    return var_export($v, true);
}

function constantName(string $name): string
{
    if (strpos($name, 'self::') === 0 || strpos($name, 'static::') === 0) {
        return $name;
    }
    return '\\' . $name;
}

function defaultOf(ReflectionParameter $p): string
{
    if ($p->isVariadic() || !$p->isOptional()) {
        return '';
    }
    try {
        if (!$p->isDefaultValueAvailable()) {
            return ' = ' . UNKNOWN;
        }
        if ($p->isDefaultValueConstant()) {
            return ' = ' . constantName($p->getDefaultValueConstantName());
        }
        return ' = ' . exportValue($p->getDefaultValue());
    } catch (Throwable $e) {
        return ' = ' . UNKNOWN;
    }
}

function params(ReflectionFunctionAbstract $f): string
{
    $out = [];
    foreach ($f->getParameters() as $p) {
        $type = typeOf($p->getType());
        $out[] = ($type === '' ? '' : $type . ' ')
            . ($p->isPassedByReference() ? '&' : '')
            . ($p->isVariadic() ? '...' : '')
            . '$' . $p->getName()
            . defaultOf($p);
    }
    return implode(', ', $out);
}

function returnType(ReflectionFunctionAbstract $f): string
{
    $t = $f->getReturnType();
    if ($t === null && has($f, 'getTentativeReturnType')) {
        $t = $f->getTentativeReturnType();
    }
    $type = typeOf($t);
    return $type === '' ? '' : ': ' . $type;
}

function visibility($m): string
{
    if ($m->isPrivate()) {
        return 'private';
    }
    return $m->isProtected() ? 'protected' : 'public';
}

function shortName(string $name): string
{
    $at = strrpos($name, '\\');
    return $at === false ? $name : substr($name, $at + 1);
}

function namespaceOf(string $name): string
{
    $at = strrpos($name, '\\');
    return $at === false ? '' : substr($name, 0, $at);
}

function names(array $names): string
{
    return implode(', ', array_map(function (string $n) {
        return '\\' . $n;
    }, $names));
}

function byName(array $items): array
{
    usort($items, function ($a, $b) {
        return strcmp($a->getName(), $b->getName());
    });
    return $items;
}

function isKeyword(string $name): bool
{
    return token_get_all('<?php ' . $name)[1][0] !== T_STRING;
}

function classHead(ReflectionClass $c, $enum): string
{
    if ($c->isInterface()) {
        return 'interface ';
    }
    if ($c->isTrait()) {
        return 'trait ';
    }
    if ($enum !== null) {
        return 'enum ';
    }
    return ($c->isAbstract() ? 'abstract ' : '') . ($c->isFinal() ? 'final ' : '')
        . (has($c, 'isReadOnly') && $c->isReadOnly() ? 'readonly ' : '') . 'class ';
}

function classStub(ReflectionClass $c): string
{
    $isInterface = $c->isInterface();
    $enum = has($c, 'isEnum') && $c->isEnum() ? new ReflectionEnum($c->getName()) : null;
    $head = classHead($c, $enum) . $c->getShortName();
    if ($enum !== null && $enum->isBacked()) {
        $head .= ': ' . $enum->getBackingType();
    }
    $interfaces = $c->getInterfaceNames();
    if ($enum !== null) {
        $interfaces = array_values(array_diff($interfaces, ENUM_INTERFACES));
    }
    sort($interfaces);
    $parent = $c->getParentClass();
    if ($parent !== false) {
        $head .= ' extends \\' . $parent->getName();
    }
    if ($interfaces !== []) {
        $head .= ($isInterface ? ' extends ' : ' implements ') . names($interfaces);
    }
    $body = [];
    $cases = [];
    if ($enum !== null) {
        foreach ($enum->getCases() as $case) {
            $cases[$case->getName()] = true;
            $body[] = '    case ' . $case->getName()
                . ($case instanceof ReflectionEnumBackedCase ? ' = ' . var_export($case->getBackingValue(), true) : '') . ';';
        }
    }
    foreach (byName($c->getReflectionConstants()) as $k) {
        if ($k->getDeclaringClass()->getName() !== $c->getName() || isset($cases[$k->getName()])) {
            continue;
        }
        $type = has($k, 'hasType') && $k->hasType() ? typeOf($k->getType()) . ' ' : '';
        $final = has($k, 'isFinal') && $k->isFinal() ? 'final ' : '';
        $body[] = '    ' . $final . visibility($k) . ' const ' . $type . $k->getName() . ' = ' . exportValue($k->getValue()) . ';';
    }
    foreach (byName($c->getProperties()) as $p) {
        if ($p->getDeclaringClass()->getName() !== $c->getName() || $enum !== null) {
            continue;
        }
        $readonly = has($p, 'isReadOnly') && $p->isReadOnly();
        $type = has($p, 'getType') ? typeOf($p->getType()) : '';
        $default = !$readonly && has($p, 'hasDefaultValue') && $p->hasDefaultValue() ? ' = ' . exportValue($p->getDefaultValue()) : '';
        $body[] = '    ' . visibility($p) . ($p->isStatic() ? ' static' : '') . ($readonly ? ' readonly' : '')
            . ($type === '' ? '' : ' ' . $type) . ' $' . $p->getName() . $default . ';';
    }
    foreach (byName($c->getMethods()) as $m) {
        if ($m->getDeclaringClass()->getName() !== $c->getName()) {
            continue;
        }
        $bodyless = $isInterface || $m->isAbstract();
        $body[] = '    ' . ($m->isAbstract() && !$isInterface ? 'abstract ' : '') . ($m->isFinal() ? 'final ' : '')
            . visibility($m) . ($m->isStatic() ? ' static' : '') . ' function ' . ($m->returnsReference() ? '&' : '')
            . $m->getName() . '(' . params($m) . ')' . returnType($m) . ($bodyless ? ';' : ' {}');
    }
    return $head . "\n{\n" . implode("\n", $body) . ($body === [] ? '' : "\n") . "}\n";
}

$blocks = [];
$constants = get_defined_constants(true);
unset($constants['user']);
$all = array_merge(...array_values($constants));
ksort($all);
foreach ($all as $name => $value) {
    if (in_array(strtolower($name), LITERAL_CONSTANTS, true)) {
        continue;
    }
    $exported = in_array($name, HOST_CONSTANTS, true) ? UNKNOWN : exportValue($value);
    $blocks[namespaceOf($name)][] = 'const ' . shortName($name) . ' = ' . $exported . ";\n";
}
$functions = get_defined_functions()['internal'];
sort($functions);
foreach ($functions as $name) {
    $f = new ReflectionFunction($name);
    if (isKeyword($f->getShortName())) {
        continue;
    }
    $blocks[$f->getNamespaceName()][] = 'function ' . ($f->returnsReference() ? '&' : '') . $f->getShortName()
        . '(' . params($f) . ')' . returnType($f) . " {}\n";
}
$classes = array_merge(get_declared_classes(), get_declared_interfaces(), get_declared_traits());
sort($classes);
foreach ($classes as $name) {
    $c = new ReflectionClass($name);
    if ($c->isInternal()) {
        $blocks[$c->getNamespaceName()][] = classStub($c);
    }
}
ksort($blocks);
echo "<?php\n";
foreach ($blocks as $namespace => $declarations) {
    echo "\nnamespace ", $namespace === '' ? '' : $namespace . ' ', "{\n\n", implode("\n", $declarations), "\n}\n";
}
