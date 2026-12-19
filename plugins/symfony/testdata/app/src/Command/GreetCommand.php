<?php
namespace App\Command;

use Symfony\Component\Console\Attribute\Argument;
use Symfony\Component\Console\Attribute\Option;
use Symfony\Component\Console\Input\InputInterface;

final class GreetCommand
{
    public function __invoke(
        InputInterface $input,
        #[Argument('Who to greet')] string $fullName,
        #[Argument('Where', 'place')] ?string $location,
        #[Argument] array $extraNames = [],
        #[Option] bool $loud = false,
        #[Option] bool $polite = true,
        #[Option] string $greeting = 'Hello',
        #[Option(name: 'times')] ?string $repeat = null,
        #[Option] array $tags = [],
    ): int {
        $name = $input->getArgument('full-name');
        $place = $input->getArgument('place');
        $extra = $input->getArgument('extra-names');
        $isLoud = $input->getOption('loud');
        $isPolite = $input->getOption('polite');
        $word = $input->getOption('greeting');
        $times = $input->getOption('times');
        $labels = $input->getOption('tags');
        return 0;
    }
}
