<?php
namespace Symfony\Component\Serializer\Normalizer;

interface DenormalizerInterface
{
    public function denormalize(mixed $data, string $type, ?string $format = null, array $context = []): mixed;
}
