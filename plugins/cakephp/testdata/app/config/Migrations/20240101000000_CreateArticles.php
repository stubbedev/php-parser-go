<?php
declare(strict_types=1);

use Migrations\BaseMigration;

class CreateArticles extends BaseMigration
{
    public function change(): void
    {
        $table = $this->table('articles');
        $table->addColumn('title', 'string', ['limit' => 255])
            ->addColumn('body', 'text', ['null' => true])
            ->addColumn('published', 'boolean', ['default' => false])
            ->addColumn('rating', 'decimal', ['null' => true])
            ->addColumn('created', 'datetime')
            ->addColumn('author_id', 'integer')
            ->create();

        $this->table('categories', ['id' => false])
            ->addColumn('slug', 'string')
            ->addColumn('published_on', 'date', ['null' => true])
            ->create();
    }
}
