<?php
namespace App\Command;

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\InputArgument;
use Symfony\Component\Console\Input\InputDefinition;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\OutputInterface;

final class ExportCommand extends Command
{
    protected function configure(): void
    {
        $this->setDefinition(new InputDefinition([
            new InputArgument('target', InputArgument::REQUIRED | InputArgument::IS_ARRAY),
            new InputOption('format', null, InputOption::VALUE_OPTIONAL),
        ]));
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        $target = $input->getArgument('target');
        $format = $input->getOption('format');
        return self::SUCCESS;
    }
}
