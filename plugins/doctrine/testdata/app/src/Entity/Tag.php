<?php
namespace App\Entity;

class Tag
{
    private int $id;

    private string $name;

    private ?Tag $parent = null;
}
