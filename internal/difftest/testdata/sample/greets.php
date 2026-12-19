<?php

namespace Sample;

trait Greets
{
    public function greet(): void
    {
        echo $nobody;
    }
}

class Alice
{
    use Greets;
}

class Bob
{
    use Greets;
}
