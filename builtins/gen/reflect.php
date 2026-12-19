<?php

const UNKNOWN_DEFAULT = '\UNKNOWN';
const RELATIVE_TYPES = ['self', 'static', 'parent'];
const OPEN_TYPES = ['mixed', 'null'];
const ENUM_INTERFACES = ['UnitEnum', 'BackedEnum'];
const LITERAL_CONSTANTS = ['true', 'false', 'null'];

if (($argv[1] ?? '') === 'meta') {
    $extensions = get_loaded_extensions();
    sort($extensions);
    echo json_encode(['version' => PHP_VERSION, 'extensions' => $extensions]);
    exit;
}

function typeOf(?ReflectionType $t): string
{
    if ($t === null) {
        return '';
    }
    if ($t instanceof ReflectionUnionType) {
        return implode('|', array_map(
            fn (ReflectionType $u) => $u instanceof ReflectionIntersectionType ? '(' . typeOf($u) . ')' : typeOf($u),
            $t->getTypes(),
        ));
    }
    if ($t instanceof ReflectionIntersectionType) {
        return implode('&', array_map('typeOf', $t->getTypes()));
    }
    $name = $t->getName();
    $lower = strtolower($name);
    $text = $t->isBuiltin() || in_array($lower, RELATIVE_TYPES, true) ? $name : '\\' . $name;
    return $t->allowsNull() && !in_array($lower, OPEN_TYPES, true) ? '?' . $text : $text;
}

function exportValue(mixed $v): string
{
    if (is_float($v) && is_nan($v)) {
        return '\NAN';
    }
    if (is_float($v) && is_infinite($v)) {
        return $v > 0 ? '\INF' : '-\INF';
    }
    if ($v instanceof UnitEnum) {
        return '\\' . get_class($v) . '::' . $v->name;
    }
    if (is_object($v)) {
        return UNKNOWN_DEFAULT;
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
    if (str_starts_with($name, 'self::') || str_starts_with($name, 'static::')) {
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
            return ' = ' . UNKNOWN_DEFAULT;
        }
        if ($p->isDefaultValueConstant()) {
            return ' = ' . constantName($p->getDefaultValueConstantName());
        }
        return ' = ' . exportValue($p->getDefaultValue());
    } catch (Throwable) {
        return ' = ' . UNKNOWN_DEFAULT;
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
    $type = typeOf($f->getReturnType() ?? $f->getTentativeReturnType());
    return $type === '' ? '' : ': ' . $type;
}

function visibility(ReflectionMethod|ReflectionProperty|ReflectionClassConstant $m): string
{
    return match (true) {
        $m->isPrivate() => 'private',
        $m->isProtected() => 'protected',
        default => 'public',
    };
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
    return implode(', ', array_map(fn (string $n) => '\\' . $n, $names));
}

function classStub(ReflectionClass $c): string
{
    $isInterface = $c->isInterface();
    $enum = $c->isEnum() ? new ReflectionEnum($c->getName()) : null;
    $head = match (true) {
        $isInterface => 'interface ',
        $c->isTrait() => 'trait ',
        $enum !== null => 'enum ',
        default => ($c->isAbstract() ? 'abstract ' : '') . ($c->isFinal() ? 'final ' : '') . ($c->isReadOnly() ? 'readonly ' : '') . 'class ',
    };
    $head .= $c->getShortName();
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
    $constants = $c->getReflectionConstants();
    usort($constants, fn ($a, $b) => strcmp($a->getName(), $b->getName()));
    foreach ($constants as $k) {
        if ($k->getDeclaringClass()->getName() !== $c->getName() || isset($cases[$k->getName()])) {
            continue;
        }
        $type = method_exists($k, 'hasType') && $k->hasType() ? typeOf($k->getType()) . ' ' : '';
        $body[] = '    ' . ($k->isFinal() ? 'final ' : '') . visibility($k) . ' const ' . $type . $k->getName() . ' = ' . exportValue($k->getValue()) . ';';
    }
    $properties = $c->getProperties();
    usort($properties, fn ($a, $b) => strcmp($a->getName(), $b->getName()));
    foreach ($properties as $p) {
        if ($p->getDeclaringClass()->getName() !== $c->getName() || $enum !== null) {
            continue;
        }
        $type = typeOf($p->getType());
        $default = !$p->isReadOnly() && $p->hasDefaultValue() ? ' = ' . exportValue($p->getDefaultValue()) : '';
        $body[] = '    ' . visibility($p) . ($p->isStatic() ? ' static' : '') . ($p->isReadOnly() ? ' readonly' : '')
            . ($type === '' ? '' : ' ' . $type) . ' $' . $p->getName() . $default . ';';
    }
    $methods = $c->getMethods();
    usort($methods, fn ($a, $b) => strcmp($a->getName(), $b->getName()));
    foreach ($methods as $m) {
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
    $blocks[namespaceOf($name)][] = 'const ' . shortName($name) . ' = ' . exportValue($value) . ";\n";
}
$functions = get_defined_functions()['internal'];
sort($functions);
foreach ($functions as $name) {
    $f = new ReflectionFunction($name);
    if (token_get_all('<?php ' . $f->getShortName())[1][0] !== T_STRING) {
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
