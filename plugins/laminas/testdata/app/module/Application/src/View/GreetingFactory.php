<?php

namespace Application\View;

class GreetingFactory
{
    public function __invoke(): Greeting
    {
        return new Greeting();
    }
}
