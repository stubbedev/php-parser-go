<?php
namespace App\Models;

use Database\Factories\Profiles\ProfileMaker;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

class Profile extends Model
{
    /** @use HasFactory<ProfileMaker> */
    use HasFactory;
}
