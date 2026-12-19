<?php
namespace Symfony\Component\Form;

interface FormBuilderInterface
{
    public function add(string $child, ?string $type = null, array $options = []): static;

    public function getForm(): FormInterface;

    public function getData(): mixed;
}
