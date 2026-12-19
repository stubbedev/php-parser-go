<?php

namespace App\Models;

use App\Entities\News;
use CodeIgniter\Model;

class NewsModel extends Model
{
    protected $table = 'news';

    protected $returnType = News::class;

    protected array $casts = [
        'published' => 'bool',
    ];
}
