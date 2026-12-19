<?php
namespace App\Entity;

enum Status: string
{
    case Active = 'active';
    case Banned = 'banned';
}
