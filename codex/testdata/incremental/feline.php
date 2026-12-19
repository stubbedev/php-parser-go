<?php

namespace Zoo;

/** @extends Pet<Person> */
abstract class Feline extends Pet
{
    public function purr(): void {}
}
