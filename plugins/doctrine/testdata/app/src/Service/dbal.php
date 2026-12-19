<?php
namespace App\Service;

use App\Entity\User;
use Doctrine\Common\Collections\ArrayCollection;
use Doctrine\Common\Collections\Criteria;
use Doctrine\ORM\EntityManagerInterface;

function dbal(EntityManagerInterface $em): void
{
    $connection = $em->getConnection();
    $row = $connection->fetchAssociative('SELECT 1');
    $value = $connection->fetchOne('SELECT 1');
    $rows = $connection->fetchAllAssociative('SELECT 1');
    $column = $connection->fetchFirstColumn('SELECT 1');
}

/** @param ArrayCollection<int, User> $loaded */
function collections(EntityManagerInterface $em, User $user, ArrayCollection $loaded): void
{
    $criteria = Criteria::create()->where('x')->orderBy(['email' => 'ASC']);
    $matched = $em->getRepository(User::class)->matching($criteria);
    $first = $matched->first();
    $posts = $user->getPosts();
    $matchedPosts = $posts->matching($criteria);
    $values = $matchedPosts->getValues();
    $inMemory = $loaded->matching($criteria);
    $memoryFirst = $inMemory->first();
}
