<?php
namespace Symfony\Component\Form;

interface FormFactoryInterface
{
    public function create(string $type = 'Symfony\Component\Form\Extension\Core\Type\FormType', mixed $data = null, array $options = []): FormInterface;

    public function createNamed(string $name, string $type = 'Symfony\Component\Form\Extension\Core\Type\FormType', mixed $data = null, array $options = []): FormInterface;

    public function createBuilder(string $type = 'Symfony\Component\Form\Extension\Core\Type\FormType', mixed $data = null, array $options = []): FormBuilderInterface;
}
