<?php
namespace App\Service;

use App\Document\Article;
use App\Entity\Post;
use App\Entity\Profile;
use App\Entity\Tag;
use App\Entity\User;
use Doctrine\ODM\MongoDB\DocumentManager;
use Doctrine\ORM\EntityManagerInterface;
use Doctrine\Persistence\ManagerRegistry;
use Doctrine\Persistence\ObjectManager;

function repositories(EntityManagerInterface $em, ManagerRegistry $registry, ObjectManager $om, DocumentManager $dm): void
{
    $users = $em->getRepository(User::class);
    $posts = $em->getRepository(Post::class);
    $profiles = $em->getRepository(Profile::class);
    $tags = $om->getRepository(Tag::class);
    $viaRegistry = $registry->getRepository(User::class);
    $articles = $dm->getRepository(Article::class);
    $byName = $em->getRepository('App\Entity\Post');
    $unmapped = $em->getRepository(\stdClass::class);
    $found = $users->find(1);
    $all = $users->findAll();
    $some = $users->findBy(['email' => 'a']);
    $one = $users->findOneBy(['email' => 'a']);
    $post = $posts->find(1);
    $postList = $posts->findAll();
    $postOne = $posts->findOneBy(['title' => 'x']);
    $profile = $profiles->find(1);
    $tag = $tags->findOneBy(['name' => 'php']);
    $article = $articles->find('x');
    $registered = $viaRegistry->find(1);
    $direct = $em->find(User::class, 1);
    $reference = $em->getReference(Post::class, 1);
    $own = $users->findOneByEmail('a');
}

function magic(EntityManagerInterface $em, DocumentManager $dm): void
{
    $users = $em->getRepository(User::class);
    $byEmail = $users->findByEmail('a');
    $oneByEmail = $users->findOneByEmail('a');
    $oneByNickname = $users->findOneByNickname('n');
    $byStatus = $users->findByStatus(\App\Entity\Status::Active);
    $countActive = $users->countByActive(true);
    $byCreated = $users->findByCreatedAt(new \DateTimeImmutable());
    $byProfile = $users->findOneByProfile(null);
    $byUnknown = $users->findByPassword('x');
    $byPosts = $users->findByPosts(1);
    $posts = $em->getRepository(Post::class);
    $byAuthor = $posts->findByAuthor(1);
    $byTitleSorted = $posts->findByTitle('x', ['views' => 'DESC'], 10, 0);
    $tooMany = $posts->countByTitle('x', 'y');
    $tags = $em->getRepository(Tag::class);
    $byWeight = $tags->findOneByWeight(1.5);
    $articles = $dm->getRepository(Article::class);
    $byTitle = $articles->findByTitle('x');
    $byRelated = $articles->findOneByRelated('x');
    $articleCount = $articles->countByTitle('x');
    $profiles = $em->getRepository(Profile::class);
    $byAge = $profiles->findByAge(30);
    $byUnmapped = $profiles->findByUnmapped('x');
}
