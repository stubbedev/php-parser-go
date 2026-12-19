<?php
namespace App\Service;

use App\Entity\Post;
use App\Entity\User;
use App\Repository\UserRepository;
use Doctrine\ORM\AbstractQuery;
use Doctrine\ORM\EntityManagerInterface;
use Doctrine\ORM\Query;
use Doctrine\ORM\QueryBuilder;

function queries(EntityManagerInterface $em, UserRepository $users, QueryBuilder $given): void
{
    $qb = $users->createQueryBuilder('u');
    $filtered = $users->createQueryBuilder('u')->where('u.active = true')->andWhere('u.email LIKE :e')->setParameter('e', 'x')->orderBy('u.email');
    $list = $filtered->getQuery()->getResult();
    $object = $filtered->getQuery()->getResult(Query::HYDRATE_OBJECT);
    $arrays = $filtered->getQuery()->getResult(AbstractQuery::HYDRATE_ARRAY);
    $arrayResult = $filtered->getQuery()->getArrayResult();
    $maybe = $filtered->getQuery()->getOneOrNullResult();
    $single = $filtered->getQuery()->getSingleResult();
    $iterated = $filtered->getQuery()->toIterable();
    $executed = $filtered->getQuery()->execute();
    $fromEm = $em->createQueryBuilder()->select('p')->from(Post::class, 'p')->getQuery()->getResult();
    $fromFirst = $em->createQueryBuilder()->from(Post::class, 'p')->select('p')->getQuery()->getOneOrNullResult();
    $fields = $em->createQueryBuilder()->select('u.email, u.nickname AS nick')->addSelect('u.balance')->from(User::class, 'u')->getQuery()->getResult();
    $fieldsOne = $users->createQueryBuilder('u')->select('u.status', 'u.createdAt')->getQuery()->getOneOrNullResult();
    $scalar = $users->createQueryBuilder('u')->select('u.email')->getQuery()->getSingleScalarResult();
    $nullableScalar = $em->createQueryBuilder()->select('p.views')->from(Post::class, 'p')->getQuery()->getSingleScalarResult();
    $count = $users->createQueryBuilder('u')->select('COUNT(u.id)')->getQuery()->getSingleScalarResult();
    $counted = $users->createQueryBuilder('u')->select('COUNT(u.id)')->getQuery()->getResult();
    $joined = $users->createQueryBuilder('u')->leftJoin('u.posts', 'p')->addSelect('p')->getQuery()->getResult();
    $joinOnly = $users->createQueryBuilder('u')->join('u.posts', 'p')->getQuery()->getResult();
    $indexed = $users->createQueryBuilder('u', 'u.id')->getQuery()->getResult();
    $otherAlias = $em->createQueryBuilder()->select('x')->from(User::class, 'u')->getQuery()->getResult();
    $association = $em->createQueryBuilder()->select('p.author')->from(Post::class, 'p')->getQuery()->getResult();
    $unknownField = $em->createQueryBuilder()->select('p.nope')->from(Post::class, 'p')->getQuery()->getResult();
    $twoFroms = $em->createQueryBuilder()->select('u')->from(User::class, 'u')->from(Post::class, 'p')->getQuery()->getResult();
    $unknownBuilder = $given->getQuery()->getResult();
    $dql = $em->createQuery('SELECT u FROM App\Entity\User u')->getResult();
    $anyScalar = $em->createQuery('SELECT COUNT(u) FROM App\Entity\User u')->getSingleScalarResult();
    $expr = $qb->expr()->eq('u.email', ':email');
    $andX = $qb->expr()->andX($expr, $qb->expr()->like('u.nickname', ':n'));
    $isNull = $qb->expr()->isNull('u.nickname');
    $where = $qb->where($andX);
    $passed = takesBuilder($qb);
}

function takesBuilder(QueryBuilder $qb): Query
{
    return $qb->getQuery();
}
