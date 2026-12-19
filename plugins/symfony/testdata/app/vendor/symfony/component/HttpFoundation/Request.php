<?php
namespace Symfony\Component\HttpFoundation;

class Request
{
    public ParameterBag $attributes;
    public InputBag $request;
    public InputBag $query;
    public HeaderBag $headers;

    /**
     * @return string|resource
     */
    public function getContent(bool $asResource = false)
    {
        return '';
    }
}
