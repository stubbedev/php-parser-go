<?php
namespace App\Controller;

use App\Entity\Post;
use App\Form\DraftType;
use App\Form\PostType;
use App\Form\SearchType;
use App\Service\Clock;
use App\Service\Mailer;
use Symfony\Bundle\FrameworkBundle\Controller\AbstractController;
use Symfony\Component\DependencyInjection\ContainerInterface;
use Symfony\Component\DependencyInjection\ParameterBag\ContainerBagInterface;
use Symfony\Component\DependencyInjection\ParameterBag\ParameterBagInterface;
use Symfony\Component\Form\FormFactoryInterface;
use Symfony\Component\HttpFoundation\Request;

final class BlogController extends AbstractController
{
    public function services(ContainerInterface $container): void
    {
        $mailer = $this->container->get('app.mailer');
        $alias = $this->container->get('app.mail');
        $byClass = $this->container->get(Mailer::class);
        $clock = $container->get('app.clock');
        $nullable = $container->get('app.clock', ContainerInterface::NULL_ON_INVALID_REFERENCE);
        $missing = $container->get('app.missing');
        $has = $this->container->has('app.mailer');
        $hasNot = $this->container->has('app.missing');
        $hasClass = $container->has(Clock::class);
        $mailer->send('a');
    }

    public function parameters(ContainerInterface $container, ParameterBagInterface $bag, ContainerBagInterface $params): void
    {
        $locale = $this->getParameter('app.locale');
        $limit = $container->getParameter('app.limit');
        $debug = $bag->get('app.debug');
        $ratio = $bag->get('app.ratio');
        $limits = $params->get('app.limits');
        $list = $this->getParameter('app.list');
        $env = $this->getParameter('app.env');
        $nothing = $this->getParameter('app.nothing');
        $empty = $this->getParameter('app.empty');
        $unknown = $this->getParameter('app.unknown');
        $hasLocale = $container->hasParameter('app.locale');
        $hasMissing = $bag->has('app.missing');
    }

    public function forms(Request $request, Post $post, FormFactoryInterface $factory): void
    {
        $form = $this->createForm(PostType::class);
        $handled = $form->handleRequest($request);
        $data = $form->getData();
        $draft = $this->createForm(DraftType::class)->getData();
        $search = $this->createForm(SearchType::class, $post)->getData();
        $plain = $this->createForm(SearchType::class)->getData();
        $named = $factory->createNamed('post', PostType::class)->getData();
        $built = $this->createFormBuilder($post)->add('title')->getForm()->getData();
        echo $data->title;
    }

    public function http(Request $request): void
    {
        $query = $request->query->get('q');
        $page = $request->query->get('page', 1);
        $attribute = $request->attributes->get('id');
        $header = $request->headers->get('referer');
        $headerDefault = $request->headers->get('accept', 'text/html');
        $body = $request->getContent();
        $stream = $request->getContent(true);
    }
}
