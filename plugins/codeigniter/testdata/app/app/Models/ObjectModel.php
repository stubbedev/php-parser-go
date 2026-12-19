<?php

namespace App\Models;

use CodeIgniter\Model;

class ObjectModel extends Model
{
    protected $table = 'users';

    protected $returnType = 'object';
}
