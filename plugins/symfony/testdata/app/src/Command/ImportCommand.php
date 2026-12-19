<?php
namespace App\Command;

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\InputArgument;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\OutputInterface;

final class ImportCommand extends Command
{
    protected function configure(): void
    {
        $this
            ->addArgument('file', InputArgument::REQUIRED, 'The file')
            ->addArgument('limit', InputArgument::OPTIONAL, 'At most', 10)
            ->addArgument('tags', InputArgument::IS_ARRAY)
            ->addOption('dry-run', null, InputOption::VALUE_NONE)
            ->addOption('format', 'f', InputOption::VALUE_REQUIRED, 'Format', 'json')
            ->addOption('only', null, InputOption::VALUE_REQUIRED | InputOption::VALUE_IS_ARRAY)
            ->addOption('color', null, InputOption::VALUE_NEGATABLE)
            ->addOption('level', null, mode: InputOption::VALUE_OPTIONAL);
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        $file = $input->getArgument('file');
        $limit = $input->getArgument('limit');
        $tags = $input->getArgument('tags');
        $command = $input->getArgument('command');
        $unknown = $input->getArgument('unknown');
        $dryRun = $input->getOption('dry-run');
        $format = $input->getOption('format');
        $only = $input->getOption('only');
        $color = $input->getOption('color');
        $level = $input->getOption('level');
        $help = $input->getOption('help');
        $ansi = $input->getOption('ansi');
        $output->writeln($file);
        $output->writeln($format);
        return self::SUCCESS;
    }
}
