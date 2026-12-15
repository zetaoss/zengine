<?php

use MediaWiki\Content\WikitextContent;
use MediaWiki\Context\RequestContext;
use MediaWiki\Title\Title;
use ZetaSkin\SkinZetaSkin;

require getenv('MW_INSTALL_PATH').'/maintenance/Maintenance.php';

class DumpMenu extends Maintenance
{
    public function execute()
    {
        $services = $this->getServiceContainer();
        $anon = $services->getUserFactory()->newAnonymous('127.0.0.1');
        $admin = $services->getUserFactory()->newFromName('Admin');
        $user = $services->getUserFactory()->newFromName('Reader');
        if (! $user->addToDatabase()->isGood()) {
            $this->fatalError('cannot create the user');
        }

        $title = Title::newFromText('Check menu');
        $page = $services->getWikiPageFactory()->newFromTitle($title);
        if (! $page->doUserEditContent(new WikitextContent('text'), $admin, 'check-menu')->isGood()) {
            $this->fatalError('cannot create the page');
        }

        $menus = [
            'anon' => $this->menu($title, $anon),
            'user' => $this->menu($title, $user),
            'admin' => $this->menu($title, $admin),
        ];

        if (! $services->getWatchlistManager()->addWatch($user, $title)->isGood()) {
            $this->fatalError('cannot watch the page');
        }
        $menus['user, watched page'] = $this->menu($title, $user);

        $cascade = false;
        if (! $page->doUpdateRestrictions(['edit' => 'sysop'], ['edit' => 'infinity'], $cascade, 'check-menu', $admin)->isGood()) {
            $this->fatalError('cannot protect the page');
        }
        $menus['admin, protected page'] = $this->menu($title, $admin);

        $contentLang = $services->getContentLanguage();
        $spf = $services->getSpecialPageFactory();
        $specialPrefix = $contentLang->getNsText(NS_SPECIAL) . ':';
        $aliases = $contentLang->getSpecialPageAliases();

        $specialPages = [];
        foreach (array_unique(array_merge($spf->getNames(), array_keys($aliases))) as $canonical) {
            $candidates = array_merge([$canonical], $aliases[$canonical] ?? []);
            foreach ($candidates as $alias) {
                $key = $specialPrefix . str_replace('_', ' ', $alias);
                $special = Title::newFromText($key);
                if ($special && $special->isSpecialPage()) {
                    $resolved = $spf->resolveAlias($special->getDBkey())[0];
                    if ($resolved !== null) {
                        $specialPages[$key] = $resolved;
                    }
                }
            }
        }
        ksort($specialPages);

        $this->output(json_encode(['menus' => $menus, 'specialPages' => $specialPages], JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT) . "\n");
    }

    private function menu($title, $user)
    {
        $context = new RequestContext;
        $context->setTitle($title);
        $context->setUser($user);
        $out = $context->getOutput();
        $out->setArticleFlag(true);
        $out->setRevisionId($title->getLatestRevID());

        $skin = $this->getServiceContainer()->getSkinFactory()->makeSkin('zetaskin');
        $skin->setContext($context);
        $context->setSkin($skin);
        $skin->buildSidebar();
        (new ReflectionMethod($skin, 'buildContentNavigationUrlsInternal'))->invoke($skin);

        $vars = [];
        SkinZetaSkin::onMakeGlobalVariablesScript($vars, $out);

        return array_map('array_keys', $vars['menu']);
    }
}

$maintClass = DumpMenu::class;

require RUN_MAINTENANCE_IF_MAIN;
