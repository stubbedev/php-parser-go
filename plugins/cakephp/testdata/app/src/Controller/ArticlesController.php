<?php
declare(strict_types=1);

namespace App\Controller;

use Cake\ORM\TableRegistry;

class ArticlesController extends AppController
{
    public function index(): void
    {
        $table = $this->Articles;
        $default = $this->fetchTable();
        $users = $this->fetchTable('Users');
        $posts = $this->fetchTable('Blog.Posts');
        $located = $this->getTableLocator()->get('Comments');
        $registry = TableRegistry::getTableLocator()->get('Tags');
        $unknown = $this->fetchTable('Nothing');
        $query = $this->Articles->find();
        $first = $this->Articles->find()->where(['id' => 1])->first();
        $firstOrFail = $this->Articles->find('published')->firstOrFail();
        $all = $this->Articles->find()->all();
        $list = $this->Articles->find()->toArray();
        $one = $this->Articles->get(1);
        $fresh = $this->Articles->newEmptyEntity();
        $many = $this->Articles->newEntities([]);
        $saved = $this->Articles->save($fresh);
        $remark = $users->Articles->get(1);
        $remarks = $this->fetchTable('Comments')->get(2);
        $address = $this->fetchTable('Addresses')->get(3);
        $category = $this->fetchTable('Categories')->get(4);
        $post = $posts->get(5);
        $flash = $this->Flash;
        $loaded = $this->loadComponent('Flash');
        $title = $one->title;
        $upper = $one->title_upper;
        $body = $one->body;
        $published = $one->published;
        $rating = $one->rating;
        $created = $one->created;
        $author = $one->author;
        $comments = $one->comments;
        $labels = $one->labels;
        $cover = $one->cover;
        $slug = $category->slug;
        $publishedOn = $category->published_on;
        $nothing = $one->nothing;
        $this->Flash->success('Saved');
        $this->Articles->find()->notAQueryMethod();
    }
}
