<?php
declare(strict_types=1);

namespace App\Model\Table;

use Cake\ORM\Query\SelectQuery;
use Cake\ORM\Table;

class ArticlesTable extends Table
{
    public function initialize(array $config): void
    {
        parent::initialize($config);
        $this->setTable('articles');
        $this->addBehavior('Timestamp');
        $this->addBehavior('Blog.Sluggable');
        $this->belongsTo('Authors', ['className' => 'Users', 'foreignKey' => 'author_id']);
        $this->hasMany('Comments');
        $this->belongsToMany('Tags')->setProperty('labels');
        $this->hasOne('Covers')->setClassName(CategoriesTable::class);
    }

    public function findPublished(SelectQuery $query): SelectQuery
    {
        return $query->where(['published' => true]);
    }

    public function authorNames(): void
    {
        $authors = $this->Authors;
        $authorQuery = $this->Authors->find();
        $author = $this->Authors->get(1);
        $comments = $this->Comments->find()->all();
        $target = $this->Tags->getTarget();
        $nested = $this->Authors->Articles;
        $touched = $this->touch($this->newEmptyEntity());
        $slug = $this->slug('Hello');
        $byTitle = $this->findByTitle('x');
        $missing = $this->Nope;
        $wrongSlug = $this->slug(5);
        $this->Authors->get(1)->undefinedMethod();
    }
}
