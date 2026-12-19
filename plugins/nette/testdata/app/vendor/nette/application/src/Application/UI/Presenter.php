<?php

namespace Nette\Application\UI;

abstract class Presenter extends Control
{
    /** @var array<callable(self): void> */
    public array $onStartup = [];
}
