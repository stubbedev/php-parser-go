<?php
namespace App\Entity;

use Doctrine\ORM\Mapping as ORM;

/**
 * @ORM\Entity(repositoryClass="App\Repository\PostRepository")
 * @ORM\Table(name="posts", indexes={@ORM\Index(columns={"title"})})
 */
class Post
{
    /**
     * @ORM\Id
     * @ORM\Column(type="integer")
     */
    private $id;

    /** @ORM\Column(type="string", length=200) */
    private $title;

    /** @ORM\Column(type="integer", nullable=true) */
    private $views;

    /** @ORM\Column(type="datetime") */
    private $publishedAt;

    /** @ORM\ManyToOne(targetEntity="User", inversedBy="posts") */
    private $author;

    /** @ORM\ManyToMany(targetEntity=Tag::class) */
    private $tags;
}
