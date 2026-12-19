<?php

namespace Ext;

class Widget
{
    public function spin(): void
    {
    }
}

class Container
{
    /** @return mixed */
    public function make(string $class)
    {
        return null;
    }
}

/** @return mixed */
function resolve(string $class)
{
    return null;
}

function check(mixed $value): bool
{
    return $value !== null;
}

class Magic
{
}

function demo(Container $container, ?Widget $maybe, Magic $magic): void
{
    resolve(Widget::class)->spin();
    resolve(Widget::class)->missing();
    $container->make(Widget::class)->missing();
    if (check($maybe)) {
        $maybe->spin();
    }
    $maybe->spin();
    $magic->magic(1);
    $magic->magic('one');
    $magic->other();
    echo $magic->prop;
    echo $magic->absent;
}
