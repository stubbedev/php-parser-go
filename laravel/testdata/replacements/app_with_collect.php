<?php
use Illuminate\Support\Facades\Facade;
return ['aliases' => collect(Facade::defaultAliases()->all())->except(['Redis'])->merge(['Str' => 'Illuminate\Support\Str'])->toArray()];