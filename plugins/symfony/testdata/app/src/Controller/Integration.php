<?php
namespace App\Controller;

use App\Entity\Post;
use App\Message\SendEmail;
use Symfony\Component\Messenger\Envelope;
use Symfony\Component\Messenger\MessageBusInterface;
use Symfony\Component\Messenger\Stamp\HandledStamp;
use Symfony\Component\Serializer\Normalizer\DenormalizerInterface;
use Symfony\Component\Serializer\SerializerInterface;
use Symfony\Contracts\Cache\CacheInterface;
use Symfony\Contracts\EventDispatcher\EventDispatcherInterface;

function integration(MessageBusInterface $bus, EventDispatcherInterface $events, SerializerInterface $serializer, DenormalizerInterface $denormalizer, CacheInterface $cache): void
{
    $envelope = $bus->dispatch(new SendEmail('a'));
    $handled = $envelope->last(HandledStamp::class);
    $stamps = $envelope->all(HandledStamp::class);
    $event = $events->dispatch(new SendEmail('b'));
    $one = $serializer->deserialize('{}', Post::class, 'json');
    $many = $serializer->deserialize('[]', Post::class . '[]', 'json');
    $denormalized = $denormalizer->denormalize([], Post::class);
    $cached = $cache->get('key', fn (): int => 42);
    echo $handled->getResult();
}
