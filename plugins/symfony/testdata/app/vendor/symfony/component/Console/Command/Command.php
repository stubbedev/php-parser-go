<?php
namespace Symfony\Component\Console\Command;

use Symfony\Component\Console\Input\InputDefinition;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Output\OutputInterface;

class Command
{
    public const SUCCESS = 0;

    protected function configure(): void
    {
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        return self::SUCCESS;
    }

    public function setDefinition(InputDefinition $definition): static
    {
        return $this;
    }

    public function addArgument(string $name, ?int $mode = null, string $description = '', mixed $default = null): static
    {
        return $this;
    }

    public function addOption(string $name, string|array|null $shortcut = null, ?int $mode = null, string $description = '', mixed $default = null): static
    {
        return $this;
    }
}
