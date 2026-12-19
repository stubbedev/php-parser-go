<?php

namespace CodeIgniter\Database;

abstract class Migration
{
    /**
     * @var Forge
     */
    protected $forge;

    abstract public function up();

    abstract public function down();
}
