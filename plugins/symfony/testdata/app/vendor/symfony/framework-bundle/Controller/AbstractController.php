<?php
namespace Symfony\Bundle\FrameworkBundle\Controller;

use Psr\Container\ContainerInterface;
use Symfony\Component\Form\FormBuilderInterface;
use Symfony\Component\Form\FormInterface;

abstract class AbstractController
{
    protected ContainerInterface $container;

    protected function getParameter(string $name): array|bool|string|int|float|\UnitEnum|null
    {
        return null;
    }

    protected function createForm(string $type, mixed $data = null, array $options = []): FormInterface
    {
        throw new \LogicException();
    }

    protected function createFormBuilder(mixed $data = null, array $options = []): FormBuilderInterface
    {
        throw new \LogicException();
    }
}
