<?php
namespace app\controllers;

use app\models\Archive;
use app\models\Order;
use app\models\User;

function records(User $user, Order $order): void
{
    $query = Order::find();
    $filtered = Order::find()->where(['id' => 1]);
    $one = Order::find()->where(['id' => 1])->one();
    $all = Order::find()->all();
    $rows = Order::find()->asArray()->all();
    $row = Order::find()->asArray()->one();
    $users = User::find();
    $active = User::find()->active()->one();
    $archived = Archive::find()->all();
    $relation = $user->hasMany(Order::class, ['user_id' => 'id']);
    $orders = $user->orders;
    $profile = $user->profile;
    $buyer = $order->user;
    $customer = $order->customer;
    $ordersQuery = $user->getOrders();
    $viaQuery = $user->getOrders()->one();
    $total = $order->total;
    $fullName = $user->fullName;
    $label = $user->label;
    $column = $user->some_column;
}

function behaviors(User $user, Archive $archive): void
{
    $deleted = $user->softDelete();
    $wrong = $user->softDelete('yes');
    $isDeleted = $user->isDeleted;
    $attribute = $user->deletedAttribute;
    $created = $user->createdAtAttribute;
    $touched = $user->touch('updated_at');
    $inherited = $archive->softDelete();
    $order = (new Order())->softDelete();
}
