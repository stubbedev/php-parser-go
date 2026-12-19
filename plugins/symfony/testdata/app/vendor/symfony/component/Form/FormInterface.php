<?php
namespace Symfony\Component\Form;

interface FormInterface
{
    public function getData(): mixed;

    public function handleRequest(mixed $request = null): static;

    public function isSubmitted(): bool;
}
