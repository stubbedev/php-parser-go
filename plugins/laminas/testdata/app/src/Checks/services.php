<?php

namespace Checks;

use Application\Service\Mailer;
use Laminas\Db\Adapter\Adapter;
use Laminas\Db\Adapter\ParameterContainer;
use Laminas\Db\ResultSet\ResultSetInterface;
use Laminas\Form\FormElementManager;
use Laminas\Mvc\Controller\ControllerManager;
use Laminas\Mvc\Controller\PluginManager;
use Laminas\ServiceManager\ServiceManager;
use Laminas\View\HelperPluginManager;
use Laminas\View\Renderer\PhpRenderer;
use Psr\Container\ContainerInterface;

function services(ContainerInterface $container, ServiceManager $sm, string $name): void
{
    $mailer = $container->get('mailer');
    $mail = $container->get('mail');
    $byClass = $container->get(Mailer::class);
    $app = $sm->get('application');
    $config = $sm->get('Config');
    $clock = $sm->get('clock');
    $settings = $sm->build('settings');
    $ping = $container->get('ping');
    $forms = $container->get('FormElementManager');
    $ignored = $container->get('ignored');
    $unknown = $container->get('nope');
    $dynamic = $container->get($name);
}

function managers(ControllerManager $controllers, PluginManager $plugins, HelperPluginManager $helpers, FormElementManager $elements): void
{
    $controller = $controllers->get('index');
    $params = $plugins->get('params');
    $greeting = $helpers->get('greeting');
    $email = $elements->get('email');
    $text = $elements->get('text');
}

function options(ContainerInterface $container): void
{
    $settings = $container->get('settings');
    $site = $settings->siteName;
    $snake = $settings->site_name;
    $debug = $settings->debug;
}

function renderer(PhpRenderer $view): void
{
    $escaped = $view->escapeHtml('<b>');
    $greeting = $view->greeting();
    $hello = $view->greeting()->hello();
    $plugin = $view->plugin('greeting');
    $missing = $view->nothing();
}

function database(Adapter $db, ParameterContainer $parameters, ResultSetInterface $prototype): void
{
    $statement = $db->query('SELECT 1');
    $prepared = $db->query('SELECT 1', 'prepare');
    $executed = $db->query('SELECT 1', 'execute');
    $bound = $db->query('SELECT ?', [1]);
    $contained = $db->query('SELECT ?', $parameters);
    $custom = $db->query('SELECT 1', 'execute', $prototype);
}
