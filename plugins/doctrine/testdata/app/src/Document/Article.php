<?php
namespace App\Document;

use App\Repository\ArticleRepository;
use Doctrine\ODM\MongoDB\Mapping\Annotations as ODM;

#[ODM\Document(repositoryClass: ArticleRepository::class)]
class Article
{
    #[ODM\Id]
    private string $id;

    #[ODM\Field(type: 'string')]
    private string $title;

    #[ODM\Field(type: 'int', nullable: true)]
    private ?int $rating = null;

    #[ODM\ReferenceMany(targetDocument: Article::class)]
    private $related;
}
