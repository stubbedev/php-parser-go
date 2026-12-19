<?php
namespace Cake\ORM;

use Cake\Datasource\EntityInterface;
use Cake\Datasource\RepositoryInterface;
use Cake\ORM\Association\BelongsTo;
use Cake\ORM\Association\BelongsToMany;
use Cake\ORM\Association\HasMany;
use Cake\ORM\Association\HasOne;
use Cake\ORM\Query\SelectQuery;

/**
 * @template TBehaviors of array<string, \Cake\ORM\Behavior> = array{}
 * @template TEntity of \Cake\Datasource\EntityInterface = \Cake\Datasource\EntityInterface
 */
class Table implements RepositoryInterface
{
    protected ?string $_table = null;

    protected ?string $_entityClass = null;

    public function __construct(array $config = [])
    {
        $this->initialize($config);
    }

    public function initialize(array $config): void
    {
    }

    public function getAlias(): string
    {
        return '';
    }

    /**
     * @return $this
     */
    public function setTable(string $table)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function setEntityClass(string $name)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function addBehavior(string $name, array $options = [])
    {
        return $this;
    }

    /**
     * @return \Cake\ORM\Association\BelongsTo<\Cake\ORM\Table>
     */
    public function belongsTo(string $associated, array $options = []): BelongsTo
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\ORM\Association\HasOne<\Cake\ORM\Table>
     */
    public function hasOne(string $associated, array $options = []): HasOne
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\ORM\Association\HasMany<\Cake\ORM\Table>
     */
    public function hasMany(string $associated, array $options = []): HasMany
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\ORM\Association\BelongsToMany<\Cake\ORM\Table>
     */
    public function belongsToMany(string $associated, array $options = []): BelongsToMany
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\ORM\Query\SelectQuery<TEntity>
     */
    public function find(string $type = 'all', mixed ...$args): SelectQuery
    {
        throw new \LogicException();
    }

    /**
     * @return TEntity
     */
    public function get(mixed $primaryKey, array|string $finder = 'all', mixed ...$args): EntityInterface
    {
        throw new \LogicException();
    }

    /**
     * @return TEntity
     */
    public function newEmptyEntity(): EntityInterface
    {
        throw new \LogicException();
    }

    /**
     * @return TEntity
     */
    public function newEntity(array $data, array $options = []): EntityInterface
    {
        throw new \LogicException();
    }

    /**
     * @return array<TEntity>
     */
    public function newEntities(array $data, array $options = []): array
    {
        return [];
    }

    /**
     * @template TSavedEntity of \Cake\Datasource\EntityInterface
     * @param TSavedEntity $entity
     * @return TSavedEntity|false
     */
    public function save(EntityInterface $entity, array $options = []): EntityInterface|false
    {
        return false;
    }

    /**
     * @template TPatchedEntity of \Cake\Datasource\EntityInterface
     * @param TPatchedEntity $entity
     * @return TPatchedEntity
     */
    public function patchEntity(EntityInterface $entity, array $data, array $options = []): EntityInterface
    {
        return $entity;
    }

    public function __call(string $method, array $args): mixed
    {
        return null;
    }

    public function __get(string $property): Association
    {
        throw new \LogicException();
    }
}
