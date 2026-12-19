<?php
namespace App;

use Base\Model;
use Contracts\{Jsonable, Arrayable as Arr};

/** A user. */
final class User extends Model implements Jsonable, Arr {
    use HasName, \Traits\Timestamps;

    public const int LIMIT = 10;
    private static ?self $instance = null;
    public private(set) string $name, $email = 'x';

    public function __construct(protected readonly int|string $id, private ?Model ...$rest) {}

    abstract protected static function &find(int $id, (Jsonable&Arr)|null $with = null): static;
}

interface Repo extends \Countable, Arr {}
trait HasName {}
enum Status: string implements Jsonable {
    case Active = 'a';
    const DEFAULT = self::Active;
}
function helper(array &$a): void {}
const VERSION = '1.0', DEBUG = false;
define('LEGACY', 1);
\define('App\Other', 2);
define(__NAMESPACE__ . '\FROM_NS', 3);
define($dynamic, 4);
$x = new class {};
require_once __DIR__ . '/bootstrap.php';
$root = dirname(__DIR__);
include $root . '/config/app.php';
require 'lib/legacy.php';
include_once './local.php';
require '/etc/php/shared.php';
require $dynamic;
function load() { require $root . '/x.php'; require dirname(__FILE__) . '/y.php'; }
define('ABSPATH', __DIR__ . '/');
foreach (['Old\\Name' => \App\Model::class, 'Other' => 'App\\Other'] as $alias => $class) { if (!class_exists($alias)) { class_alias($class, $alias); } }
foreach (['LOOP_A' => 1, 'LOOP_B' => 2] as $name => $value) define($name, $value);
$alias = 'Stale'; foreach ($runtime as $alias => $class) class_alias('A', $alias);
foreach (['X' => 'Y'] as $alias => $class) { $class .= 'Z'; class_alias($class, $alias); }
require_once ABSPATH . WPINC . '/load.php';
class_alias(User::class, 'LegacyUser');
\class_alias('\Base\Model', 'App\Model', false);
if (!defined('GUARDED_IF')) { define('GUARDED_IF', 1); }
defined('GUARDED_OR') or define('GUARDED_OR', 2);
if (!defined('OTHER')) { define('UNGUARDED', 3); }
if (\defined('GUARDED_ELSE')) {} else { define('GUARDED_ELSE', 4); }
if (PHP_VERSION_ID > 80000 && !defined('GUARDED_AND')) define('GUARDED_AND', 5);
!defined('GUARDED_EXPR') && define('GUARDED_EXPR', 6);
if (!defined('GUARDED_ELSEIF')) {} elseif (!defined('GUARDED_ELSEIF')) { define('GUARDED_ELSEIF', 7); }
foreach (['LOOP_C' => 8] as $name => $value) { if (!defined($name)) define($name, $value); }
function defaults() { if (!defined('IN_FUNCTION')) { define('IN_FUNCTION', 9); } define('AFTER_GUARD', 10); }
