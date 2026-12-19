<?php
namespace App\Models;

use App\Builders\CommentBuilder;
use Illuminate\Database\Eloquent\Model;

class Comment extends Model
{
    public function newEloquentBuilder($query): CommentBuilder
    {
        return new CommentBuilder();
    }
}
