<?php

namespace App;

use Countable;
use App\Contracts\Repository as Repo;

/**
 * @template-covariant TModel of Model
 * @template TKey of array-key = int
 * @extends Base<TModel>
 * @implements Repo<TKey, TModel>
 * @mixin Builder<TModel>
 * @phpstan-type Row array{id: int, name: non-empty-string}
 * @phpstan-import-type Filter from Query as Where
 * @property-read int $count
 * @property TModel|null $first
 * @method static self make(TKey $key, string ...$names)
 * @method list<Row> rows(Where $where = null)
 * @deprecated
 * @psalm-immutable
 */
final class Collection extends Base implements Repo, Countable
{
    use HasItems, HasKeys {
        HasItems::get insteadof HasKeys;
        HasKeys::get as protected getKey;
    }

    public const int LIMIT = 10;
    protected const NAMES = ['a' => 1, 'b' => -2.5, 'c' => self::LIMIT];
    private const LIST = [1, 2, 'three'];

    /** @var array<TKey, TModel> */
    private array $items = [];

    public static ?string $label = null;

    public function __construct(
        /** @var list<Row> */
        public readonly array $rows,
        protected int|string $id = 'x',
        private(set) ?Model $model = null,
    ) {}

    /**
     * @template T
     * @param callable(TModel): T $map
     * @param-out int $count
     * @phpstan-return list<T>
     * @psalm-return array<T>
     * @throws \RuntimeException
     * @phpstan-assert-if-true !null $this->model
     * @phpstan-self-out static<int>
     */
    public function map(callable $map, ?int &$count = null, Model $fallback = null): array
    {
        return [];
    }

    abstract protected function &reference(): static;

    public function count(): int { return 0; }
}

interface Shape extends Countable, \Stringable {}

trait HasItems
{
    public function get(): mixed { return null; }
}

enum Suit: string implements Shape
{
    case Hearts = 'H';
    case Spades = 'S';

    const Wild = self::Spades;
}

/**
 * @template T of object
 * @param class-string<T> $class
 * @return T
 */
function make(string $class, int $times = 1 << 2): object
{
    return new $class();
}

const VERSION = '1.' . '2', DEBUG = false;

define('App\ROOT', __DIR__ . '/root');

/** @var non-empty-list<int> */
const PRIMES = [2, 3, 5];

function wide(A|B|C|D|E|F|G|H|I|J|K|L|M|N|O|P|Q|R $value): A|B|C|D|E|F|G|H|I|J|K|L|M|N|O|P|Q|R|null { return null; }
